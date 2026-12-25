package executor

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/rs-assistant/rs/internal/config"
	"github.com/rs-assistant/rs/internal/history"
	"github.com/rs-assistant/rs/internal/osadapter"
	"github.com/rs-assistant/rs/internal/planner"
	"github.com/rs-assistant/rs/internal/security"
)

// ExecOptions carries explicit user confirmation metadata and execution mode.
type ExecOptions struct {
	Approved           bool
	ConfirmationPhrase string
	Token              *security.ApprovalToken
	OpenTerminal       bool // Launch approved external command(s) in a compact real terminal window
	Interactive        bool // Attach stdin/stdout/stderr directly (used by CLI TTY for real sudo password prompt)
}

// Result summarizes the outcome of executing an approved RS Plan.
type Result struct {
	PlanID           string `json:"plan_id"`
	ActionID         string `json:"action_id"`
	Success          bool   `json:"success"`
	ExitCode         int    `json:"exit_code"`
	Stdout           string `json:"stdout"`
	Stderr           string `json:"stderr"`
	DurationMS       int64  `json:"duration_ms"`
	SnapshotID       string `json:"snapshot_id,omitempty"`
	Error            string `json:"error,omitempty"`
	Redacted         int    `json:"redacted_count,omitempty"`
	TerminalLaunched bool   `json:"terminal_launched,omitempty"`
	TerminalApp      string `json:"terminal_app,omitempty"`
	TerminalPID      int    `json:"terminal_pid,omitempty"`
}

// Executor executes validated plans without ever invoking a shell interpreter.
type Executor struct {
	cfg     *config.Config
	store   *history.Store
	tokens  *security.TokenManager
	anomaly *security.AnomalyDetector
}

// New creates a hardened Executor bound to configuration, audit DB, HMAC tokens, and anomaly monitor.
func New(cfg *config.Config, store *history.Store, tokens *security.TokenManager, anomaly *security.AnomalyDetector) *Executor {
	return &Executor{
		cfg:     cfg,
		store:   store,
		tokens:  tokens,
		anomaly: anomaly,
	}
}

// Execute re-validates every security invariant before executing any plan step.
func (e *Executor) Execute(ctx context.Context, plan planner.Plan, opts ExecOptions) Result {
	start := time.Now()
	res := Result{PlanID: plan.PlanID, ActionID: plan.ActionID}

	// Non-negotiable hard block check (cannot be bypassed by approval!).
	if plan.HardBlocked || plan.RiskLevel == security.RiskCritical {
		e.anomaly.RecordHardBlock()
		res.Error = firstNonEmpty(plan.BlockReasonEN, "Operation is hard-blocked by non-negotiable security policy.")
		res.ExitCode = 3
		_, _ = e.store.AppendAudit("hard_block", plan.ActionID, plan.PlanID, string(plan.RiskLevel), "blocked", res.Error, nil)
		return res
	}
	if plan.Ambiguous {
		res.Error = firstNonEmpty(plan.AmbiguityEN, "Ambiguous plan cannot be executed.")
		res.ExitCode = 5
		return res
	}
	if !planner.IsAllowedAction(plan.ActionID) {
		e.anomaly.RecordHardBlock()
		res.Error = "Action is not in immutable allowlist."
		res.ExitCode = 3
		return res
	}

	// Lock mutating ops if session triggered repeated injection attempts.
	if plan.RiskLevel != security.RiskReadOnly {
		if locked, reason := e.anomaly.IsLocked(); locked {
			res.Error = reason
			res.ExitCode = 3
			_, _ = e.store.AppendAudit("security_anomaly", plan.ActionID, plan.PlanID, string(plan.RiskLevel), "blocked", reason, nil)
			return res
		}
	}

	// Explicit approval verification + replay-proof nonce consumption.
	if plan.RequiresApproval {
		if !opts.Approved {
			res.Error = "Explicit user confirmation is required before executing this plan."
			res.ExitCode = 4
			return res
		}
		if plan.RequiresPhrase && !security.AcceptedHighRiskPhrases[strings.TrimSpace(opts.ConfirmationPhrase)] {
			res.Error = "High-risk operation requires typed confirmation phrase (CONFIRM or تأیید)."
			res.ExitCode = 4
			return res
		}
		if opts.Token == nil {
			res.Error = "Missing cryptographic approval token."
			res.ExitCode = 3
			return res
		}
		if err := e.tokens.Verify(*opts.Token, plan.PlanID, plan.PlanHash); err != nil {
			e.anomaly.RecordReplay()
			res.Error = err.Error()
			res.ExitCode = 3
			_, _ = e.store.AppendAudit("security_anomaly", plan.ActionID, plan.PlanID, string(plan.RiskLevel), "blocked", err.Error(), nil)
			return res
		}
		if err := e.store.ConsumeNonce(opts.Token.Nonce, plan.PlanID); err != nil {
			e.anomaly.RecordReplay()
			res.Error = err.Error()
			res.ExitCode = 3
			_, _ = e.store.AppendAudit("security_anomaly", plan.ActionID, plan.PlanID, string(plan.RiskLevel), "blocked", err.Error(), nil)
			return res
		}
	}

	// When approved from GUI with OpenTerminal=true, launch a real compact terminal window (96x28)
	// so sudo password prompts, pacman/apt progress bars, and live output work natively.
	if opts.OpenTerminal {
		hasCmd := false
		for _, s := range plan.Steps {
			if s.Kind == "command" {
				hasCmd = true
				break
			}
		}
		if hasCmd {
			launched, err := LaunchTerminalForPlan(plan)
			if err == nil {
				res.Success = true
				res.ExitCode = 0
				res.TerminalLaunched = true
				res.TerminalApp = launched.App
				res.TerminalPID = launched.PID
				res.DurationMS = time.Since(start).Milliseconds()
				res.Stdout = fmt.Sprintf("Opened real terminal window (%s, PID %d) and started:\n", launched.App, launched.PID)
				for _, s := range plan.Steps {
					if s.Kind == "command" {
						res.Stdout += "  " + s.DisplayCmd + "\n"
					}
				}
				_, _ = e.store.AppendAudit("execute_terminal", plan.ActionID, plan.PlanID, string(plan.RiskLevel), "ok",
					fmt.Sprintf("Launched %s (PID %d): %s", launched.App, launched.PID, plan.GoalEN),
					map[string]any{"terminal_app": launched.App, "terminal_pid": launched.PID})
				return res
			}
			// No graphical terminal found (e.g. headless server) — fall back transparently to direct execution.
			res.Stderr = fmt.Sprintf("[note] Could not open GUI terminal (%v); falling back to inline execution.\n", err)
		}
	}

	timeout := time.Duration(max(e.cfg.Security.CommandTimeoutSec, 5)) * time.Second
	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var outBuf, errBuf strings.Builder
	if res.Stderr != "" {
		errBuf.WriteString(res.Stderr)
	}
	exitCode := 0
	var execErr error

	for _, step := range plan.Steps {
		if step.Kind == "builtin" {
			text, snapID, err := e.runBuiltin(execCtx, plan, step.BuiltinName)
			if snapID != "" {
				res.SnapshotID = snapID
			}
			outBuf.WriteString(text)
			if err != nil {
				execErr = err
				exitCode = 1
				errBuf.WriteString(err.Error())
				break
			}
			continue
		}

		if step.Kind == "command" {
			if err := security.CheckHardBlockArgv(step.Bin, step.Args); err != nil {
				e.anomaly.RecordHardBlock()
				execErr = err
				exitCode = 3
				errBuf.WriteString(err.Error())
				break
			}
			bin := step.Bin
			args := step.Args
			if step.RequiresRoot && os.Geteuid() != 0 {
				if !e.cfg.Security.AllowPrivilegeAction {
					execErr = fmt.Errorf("privilege elevation is disabled in RS Settings; enable it or run manually: %s", step.DisplayCmd)
					exitCode = 3
					errBuf.WriteString(execErr.Error())
					break
				}
				sudoPath, err := exec.LookPath("sudo")
				if err != nil {
					execErr = errors.New("sudo is not available on this system")
					exitCode = 1
					errBuf.WriteString(execErr.Error())
					break
				}
				bin = sudoPath
				if opts.Interactive {
					args = append([]string{step.Bin}, step.Args...)
				} else {
					args = append([]string{"-n", step.Bin}, step.Args...)
				}
			}
			if opts.Interactive {
				cmd := exec.CommandContext(ctx, bin, args...)
				cmd.Stdin = os.Stdin
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				runErr := cmd.Run()
				if runErr != nil {
					var ee *exec.ExitError
					if errors.As(runErr, &ee) {
						exitCode = ee.ExitCode()
					} else {
						exitCode = 1
					}
					execErr = runErr
					break
				}
				exitCode = 0
				continue
			}
			stdout, stderr, code, err := e.runArgv(execCtx, bin, args)
			outBuf.WriteString(stdout)
			errBuf.WriteString(stderr)
			exitCode = code
			if err != nil {
				if strings.Contains(stderr, "password is required") {
					errBuf.WriteString(fmt.Sprintf("\nTip: Click 'Run in Terminal' (or run `rs ask` in a real terminal) to enter your sudo password interactively for:\n  %s\n", step.DisplayCmd))
				}
				execErr = err
				break
			}
		}
	}

	rawOut := outBuf.String()
	rawErr := errBuf.String()
	redCount := 0
	if e.cfg.Security.RedactSecrets {
		var r1, r2 int
		rawOut, r1 = security.RedactSecrets(rawOut)
		rawErr, r2 = security.RedactSecrets(rawErr)
		redCount = r1 + r2
	}

	res.Stdout = rawOut
	res.Stderr = rawErr
	res.ExitCode = exitCode
	res.Success = execErr == nil && exitCode == 0
	res.DurationMS = time.Since(start).Milliseconds()
	res.Redacted = redCount
	if execErr != nil {
		res.Error = execErr.Error()
	}

	status := "ok"
	if !res.Success {
		if exitCode == 3 {
			status = "blocked"
		} else {
			status = "failed"
		}
	}
	_, _ = e.store.AppendAudit("execute", plan.ActionID, plan.PlanID, string(plan.RiskLevel), status,
		fmt.Sprintf("%s (exit=%d, %dms)", plan.GoalEN, res.ExitCode, res.DurationMS),
		map[string]any{
			"exit_code":   res.ExitCode,
			"duration_ms": res.DurationMS,
			"snapshot_id": res.SnapshotID,
			"redacted":    res.Redacted,
		})
	return res
}

// Rollback restores a file snapshot created by a reversible action.
func (e *Executor) Rollback(snapshotOrPlanID string) (string, error) {
	rec, err := e.store.GetSnapshot(snapshotOrPlanID)
	if err != nil {
		return "", fmt.Errorf("snapshot not found: %w", err)
	}
	if rec.Restored {
		return "", errors.New("snapshot was already restored")
	}
	data, err := os.ReadFile(rec.BackupPath)
	if err != nil {
		return "", fmt.Errorf("read snapshot backup: %w", err)
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != rec.SHA256 {
		return "", errors.New("snapshot integrity check failed (SHA-256 mismatch)")
	}
	guard := security.NewPathGuard(e.cfg.Security.AllowedRoots)
	if err := guard.WriteFileSafe(rec.OriginalPath, data, 0o600); err != nil {
		return "", fmt.Errorf("restore file: %w", err)
	}
	_ = e.store.MarkSnapshotRestored(rec.ID)
	_, _ = e.store.AppendAudit("rollback", "file.backup_and_write", rec.PlanID, string(security.RiskLow), "rolled_back",
		fmt.Sprintf("Restored snapshot %s -> %s", rec.ID, rec.OriginalPath), nil)
	return fmt.Sprintf("Restored %s from verified snapshot %s", rec.OriginalPath, rec.ID), nil
}

func (e *Executor) runArgv(ctx context.Context, bin string, args []string) (stdout, stderr string, code int, err error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	// Minimal sanitized environment to prevent LD_PRELOAD/PATH hijacking.
	cmd.Env = []string{
		"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
		"LC_ALL=C",
		"LANG=C",
		"DEBIAN_FRONTEND=noninteractive",
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		cmd.Env = append(cmd.Env, "HOME="+home)
	}
	maxBytes := int64(e.cfg.Security.MaxOutputBytes)
	outW := &limitedBuffer{limit: maxBytes}
	errW := &limitedBuffer{limit: maxBytes}
	cmd.Stdout = outW
	cmd.Stderr = errW

	runErr := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return outW.String(), errW.String(), 124, fmt.Errorf("command timed out after %ds", e.cfg.Security.CommandTimeoutSec)
	}
	if runErr != nil {
		var ee *exec.ExitError
		if errors.As(runErr, &ee) {
			return outW.String(), errW.String(), ee.ExitCode(), runErr
		}
		return outW.String(), errW.String(), 1, runErr
	}
	return outW.String(), errW.String(), 0, nil
}

func (e *Executor) runBuiltin(ctx context.Context, plan planner.Plan, name string) (string, string, error) {
	switch name {
	case "hardware_info":
		hw := osadapter.ReadHardwareSnapshot()
		var b strings.Builder
		fmt.Fprintf(&b, "CPU: %s (%d cores)\n", hw.CPUModel, hw.CPUCores)
		fmt.Fprintf(&b, "Load Avg: %.2f / %.2f / %.2f\n", hw.LoadAvg1, hw.LoadAvg5, hw.LoadAvg15)
		fmt.Fprintf(&b, "RAM: %d MB used / %d MB total (%.1f%%, %d MB available)\n", hw.MemUsedMB, hw.MemTotalMB, hw.MemUsedPct, hw.MemAvailMB)
		fmt.Fprintf(&b, "Swap: %d MB free / %d MB total\n", hw.SwapFreeMB, hw.SwapTotalMB)
		fmt.Fprintf(&b, "RS Process RSS: %d MB\n", hw.RSProcessRSS)
		fmt.Fprintf(&b, "Uptime: %s\n", (time.Duration(hw.UptimeSec) * time.Second).String())
		b.WriteString("\nMounted Disks:\n")
		for _, d := range hw.Disks {
			fmt.Fprintf(&b, "  %s (%s) -> %.1f GB used / %.1f GB total (%.1f%%, %.1f GB free)\n",
				d.MountPoint, d.FSType, gb(d.UsedBytes), gb(d.TotalBytes), d.UsedPct, gb(d.FreeBytes))
		}
		return b.String(), "", nil

	case "os_info":
		reg, _ := osadapter.LoadRegistry(filepath.Join(e.cfg.ConfigDir, "distros"))
		sc := osadapter.DetectSystem(reg, e.cfg.DistroOverride)
		var b strings.Builder
		fmt.Fprintf(&b, "OS: %s (id=%s, like=%s)\n", sc.PrettyName, sc.DistroID, sc.DistroLike)
		fmt.Fprintf(&b, "Kernel: %s | Arch: %s\n", sc.KernelVersion, sc.Architecture)
		fmt.Fprintf(&b, "User: %s (root=%v, sudo_available=%v)\n", sc.Username, sc.IsRoot, sc.CanSudo)
		fmt.Fprintf(&b, "Active Adapter: %s (%s / %s)\n", sc.Profile.ID, sc.PackageManager, sc.InitSystem)
		fmt.Fprintf(&b, "Loaded Distro Adapters: %s\n", strings.Join(sc.LoadedProfiles, ", "))
		fmt.Fprintf(&b, "Display: %s | Desktop: %s | Shell: %s\n", sc.DisplayServer, firstNonEmpty(sc.DesktopEnv, "none"), sc.Shell)
		fmt.Fprintf(&b, "Network Tools: nmcli=%v, iw=%v\n", sc.HasNetworkMgr, sc.HasIW)
		if len(sc.ActiveServices) > 0 {
			fmt.Fprintf(&b, "Active Core Services: %s\n", strings.Join(sc.ActiveServices, ", "))
		}
		return b.String(), "", nil

	case "disk_usage":
		hw := osadapter.ReadHardwareSnapshot()
		target := plan.Params["resolved_path"]
		var b strings.Builder
		b.WriteString("Filesystem Usage:\n")
		for _, d := range hw.Disks {
			fmt.Fprintf(&b, "  %-20s %-8s %6.1fG / %6.1fG (%5.1f%% used, %6.1fG free)\n",
				d.MountPoint, d.FSType, gb(d.UsedBytes), gb(d.TotalBytes), d.UsedPct, gb(d.FreeBytes))
		}
		if target != "" {
			type dirSize struct {
				name string
				size int64
			}
			entries, err := os.ReadDir(target)
			if err == nil {
				var sizes []dirSize
				for _, ent := range entries {
					select {
					case <-ctx.Done():
						break
					default:
					}
					p := filepath.Join(target, ent.Name())
					sz := boundedDirSize(ctx, p, 3, 2500)
					sizes = append(sizes, dirSize{name: ent.Name(), size: sz})
				}
				sort.Slice(sizes, func(i, j int) bool { return sizes[i].size > sizes[j].size })
				fmt.Fprintf(&b, "\nLargest entries inside %s:\n", target)
				lim := min(len(sizes), 10)
				for i := 0; i < lim; i++ {
					fmt.Fprintf(&b, "  %8.2f MB  %s\n", float64(sizes[i].size)/(1024*1024), sizes[i].name)
				}
			}
		}
		return b.String(), "", nil

	case "file_find":
		rootDir := plan.Params["resolved_root"]
		pat := strings.ToLower(plan.Params["pattern"])
		var matches []string
		maxResults := 50
		maxDepth := 8
		rootDepth := strings.Count(filepath.Clean(rootDir), string(filepath.Separator))
		err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
			if d.Type()&os.ModeSymlink != 0 {
				return nil // Do not follow symlinks (anti-escape)
			}
			depth := strings.Count(filepath.Clean(path), string(filepath.Separator)) - rootDepth
			if d.IsDir() && depth > maxDepth {
				return filepath.SkipDir
			}
			nameLower := strings.ToLower(d.Name())
			matched := strings.Contains(nameLower, pat)
			if !matched {
				if ok, _ := filepath.Match(pat, nameLower); ok {
					matched = true
				}
			}
			if matched {
				matches = append(matches, path)
				if len(matches) >= maxResults {
					return io.EOF
				}
			}
			return nil
		})
		if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, context.DeadlineExceeded) {
			return "", "", err
		}
		var b strings.Builder
		if len(matches) == 0 {
			fmt.Fprintf(&b, "No files matching %q found inside %s (max depth %d).\n", plan.Params["pattern"], rootDir, maxDepth)
		} else {
			fmt.Fprintf(&b, "Found %d match(es) inside %s:\n", len(matches), rootDir)
			for _, m := range matches {
				b.WriteString("  " + m + "\n")
			}
		}
		return b.String(), "", nil

	case "wifi_diagnose":
		var b strings.Builder
		b.WriteString("=== Wi-Fi & Network Diagnostic Report (Read-Only) ===\n")
		checks := []struct {
			title string
			bin   string
			args  []string
		}{
			{"Network Interfaces (ip addr)", "ip", []string{"-brief", "addr"}},
			{"Routing Table (ip route)", "ip", []string{"route"}},
			{"RFKill Wireless Blocks", "rfkill", []string{"list"}},
			{"NetworkManager Devices", "nmcli", []string{"device", "status"}},
			{"Available Wi-Fi Networks", "nmcli", []string{"-f", "IN-USE,SSID,SIGNAL,SECURITY", "dev", "wifi", "list"}},
		}
		for _, c := range checks {
			binPath, err := exec.LookPath(c.bin)
			if err != nil {
				fmt.Fprintf(&b, "\n[%s]: tool '%s' not installed\n", c.title, c.bin)
				continue
			}
			out, serr, _, _ := e.runArgv(ctx, binPath, c.args)
			fmt.Fprintf(&b, "\n[%s]:\n%s", c.title, strings.TrimSpace(out))
			if strings.TrimSpace(serr) != "" {
				fmt.Fprintf(&b, "\n(stderr: %s)", strings.TrimSpace(serr))
			}
			b.WriteString("\n")
		}
		if resolv, err := os.ReadFile("/etc/resolv.conf"); err == nil {
			b.WriteString("\n[DNS /etc/resolv.conf]:\n")
			for _, line := range strings.Split(string(resolv), "\n") {
				if strings.HasPrefix(line, "nameserver") || strings.HasPrefix(line, "search") {
					b.WriteString("  " + line + "\n")
				}
			}
		}
		return b.String(), "", nil

	case "error_analyze":
		var b strings.Builder
		if len(plan.KBMatches) > 0 {
			b.WriteString("=== Offline Knowledge Base Matches ===\n")
			for _, m := range plan.KBMatches {
				if plan.Language == "fa" {
					fmt.Fprintf(&b, "\n• %s (%s)\n  علت احتمالی: %s\n  اقدامات پیشنهادی:\n", m.TitleFA, m.ID, m.CauseFA)
					for _, st := range m.StepsFA {
						fmt.Fprintf(&b, "   - %s\n", st)
					}
				} else {
					fmt.Fprintf(&b, "\n• %s (%s)\n  Likely cause: %s\n  Recommended steps:\n", m.TitleEN, m.ID, m.CauseEN)
					for _, st := range m.StepsEN {
						fmt.Fprintf(&b, "   - %s\n", st)
					}
				}
			}
		} else {
			if plan.Language == "fa" {
				b.WriteString("تطبیق مستقیمی در پایگاه دانش آفلاین یافت نشد.\n")
			} else {
				b.WriteString("No exact signature matched in the offline Knowledge Base.\n")
			}
		}
		if plan.LLMExplanationFA != "" && plan.Language == "fa" {
			b.WriteString("\n=== تحلیل مدل محلی ===\n" + plan.LLMExplanationFA + "\n")
		} else if plan.LLMExplanationEN != "" {
			b.WriteString("\n=== Local LLM Analysis ===\n" + plan.LLMExplanationEN + "\n")
		}
		return b.String(), "", nil

	case "pkg_unused_fallback":
		return "No package manager orphan-listing command is defined for this distro profile. Add one in ~/.config/rs/distros/.\n", "", nil

	case "file_backup_write":
		target := plan.Params["resolved_path"]
		content := []byte(plan.Params["content"])
		guard := security.NewPathGuard(e.cfg.Security.AllowedRoots)
		if _, _, err := guard.ValidatePath(target, true); err != nil {
			return "", "", err
		}
		snapID := ""
		if orig, err := guard.ReadFileSafe(target, 4*1024*1024); err == nil {
			buf := make([]byte, 8)
			_, _ = rand.Read(buf)
			snapID = "snap-" + hex.EncodeToString(buf)
			backupPath := filepath.Join(e.cfg.SnapshotDir(), snapID+".bak")
			if err := os.WriteFile(backupPath, orig, 0o600); err != nil {
				return "", "", fmt.Errorf("create rollback snapshot: %w", err)
			}
			sum := sha256.Sum256(orig)
			_ = e.store.SaveSnapshot(history.SnapshotRecord{
				ID:           snapID,
				PlanID:       plan.PlanID,
				OriginalPath: target,
				BackupPath:   backupPath,
				SHA256:       hex.EncodeToString(sum[:]),
				CreatedAt:    time.Now().UTC().Format(time.RFC3339),
			})
		}
		if err := guard.WriteFileSafe(target, content, 0o600); err != nil {
			return "", snapID, err
		}
		msg := fmt.Sprintf("Wrote %d bytes to %s", len(content), target)
		if snapID != "" {
			msg += fmt.Sprintf(" (rollback snapshot: %s)", snapID)
		}
		return msg + "\n", snapID, nil

	case "process_top":
		procs := osadapter.TopProcesses(15)
		var b strings.Builder
		b.WriteString("=== Top Running Processes (by RAM RSS) ===\n")
		fmt.Fprintf(&b, "%-7s %-6s %-10s %-20s %s\n", "PID", "STATE", "RSS (MB)", "NAME", "COMMAND")
		for _, pr := range procs {
			fmt.Fprintf(&b, "%-7d %-6s %8.1f   %-20s %s\n", pr.PID, pr.State, pr.RSSMB, pr.Name, pr.Cmdline)
		}
		return b.String(), "", nil

	case "power_info":
		snap := osadapter.ReadPowerThermal()
		return snap.Format(), "", nil

	case "file_read":
		target := plan.Params["resolved_path"]
		guard := security.NewPathGuard(e.cfg.Security.AllowedRoots)
		data, err := guard.ReadFileSafe(target, 128*1024)
		if err != nil {
			return "", "", err
		}
		return fmt.Sprintf("=== %s (%d bytes) ===\n%s\n", target, len(data), string(data)), "", nil

	case "dir_list":
		target := plan.Params["resolved_path"]
		guard := security.NewPathGuard(e.cfg.Security.AllowedRoots)
		if _, _, err := guard.ValidatePath(target, false); err != nil {
			return "", "", err
		}
		entries, err := os.ReadDir(target)
		if err != nil {
			return "", "", err
		}
		var b strings.Builder
		fmt.Fprintf(&b, "=== %s (%d entries) ===\n", target, len(entries))
		lim := min(len(entries), 100)
		for i := 0; i < lim; i++ {
			ent := entries[i]
			info, err := ent.Info()
			if err != nil {
				continue
			}
			kind := "FILE"
			if ent.IsDir() {
				kind = "DIR "
			} else if ent.Type()&os.ModeSymlink != 0 {
				kind = "LINK"
			}
			fmt.Fprintf(&b, "  %s %10d  %s  %s\n", kind, info.Size(), info.ModTime().Format("2006-01-02 15:04"), ent.Name())
		}
		if len(entries) > lim {
			fmt.Fprintf(&b, "  ... (%d more entries omitted)\n", len(entries)-lim)
		}
		return b.String(), "", nil

	case "file_delete":
		target := plan.Params["resolved_path"]
		guard := security.NewPathGuard(e.cfg.Security.AllowedRoots)
		rootDir, rel, err := guard.ValidatePath(target, true)
		if err != nil {
			return "", "", err
		}
		if rel == "." {
			return "", "", errors.New("refusing to delete root directory")
		}
		orig, err := guard.ReadFileSafe(target, 16*1024*1024)
		if err != nil {
			return "", "", fmt.Errorf("cannot snapshot regular file before deletion: %w", err)
		}
		buf := make([]byte, 8)
		_, _ = rand.Read(buf)
		snapID := "snap-" + hex.EncodeToString(buf)
		backupPath := filepath.Join(e.cfg.SnapshotDir(), snapID+".bak")
		if err := os.WriteFile(backupPath, orig, 0o600); err != nil {
			return "", "", fmt.Errorf("create rollback snapshot: %w", err)
		}
		sum := sha256.Sum256(orig)
		_ = e.store.SaveSnapshot(history.SnapshotRecord{
			ID:           snapID,
			PlanID:       plan.PlanID,
			OriginalPath: target,
			BackupPath:   backupPath,
			SHA256:       hex.EncodeToString(sum[:]),
			CreatedAt:    time.Now().UTC().Format(time.RFC3339),
		})
		root, err := os.OpenRoot(rootDir)
		if err != nil {
			return "", snapID, err
		}
		defer root.Close()
		if err := root.Remove(rel); err != nil {
			return "", snapID, err
		}
		return fmt.Sprintf("Deleted %s (rollback snapshot saved: %s)\n", target, snapID), snapID, nil

	case "security_audit":
		n, err := e.store.VerifyChain()
		posture := osadapter.RunSecurityAudit(e.cfg.ConfigPath(), e.cfg.Security.OfflineOnly, err == nil, n)
		return posture.Format(), "", nil

	case "dns_check":
		var b strings.Builder
		b.WriteString("=== DNS & Resolver Diagnostics ===\n")
		if raw, err := os.ReadFile("/etc/resolv.conf"); err == nil {
			b.WriteString("--- /etc/resolv.conf ---\n")
			for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
				if !strings.HasPrefix(strings.TrimSpace(line), "#") && strings.TrimSpace(line) != "" {
					b.WriteString("  " + line + "\n")
				}
			}
		} else {
			fmt.Fprintf(&b, "Cannot read /etc/resolv.conf: %v\n", err)
		}
		if raw, err := os.ReadFile("/etc/hosts"); err == nil {
			lines := 0
			for _, line := range strings.Split(string(raw), "\n") {
				t := strings.TrimSpace(line)
				if t != "" && !strings.HasPrefix(t, "#") {
					lines++
				}
			}
			fmt.Fprintf(&b, "\n/etc/hosts active entries: %d\n", lines)
		}
		if e.cfg.Security.OfflineOnly {
			b.WriteString("\nOffline-only mode active: skipping external DNS queries.\n")
		}
		return b.String(), "", nil

	case "storage_largest":
		rootDir := plan.Params["resolved_root"]
		type fileEntry struct {
			path string
			size int64
		}
		var files []fileEntry
		maxDepth := 6
		rootDepth := strings.Count(filepath.Clean(rootDir), string(filepath.Separator))
		visited := 0
		_ = filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || visited >= 15000 {
				return filepath.SkipDir
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
			if d.Type()&os.ModeSymlink != 0 {
				return nil
			}
			if d.IsDir() {
				if strings.Count(filepath.Clean(path), string(filepath.Separator))-rootDepth > maxDepth {
					return filepath.SkipDir
				}
				return nil
			}
			if info, ierr := d.Info(); ierr == nil {
				files = append(files, fileEntry{path: path, size: info.Size()})
				visited++
			}
			return nil
		})
		sort.Slice(files, func(i, j int) bool { return files[i].size > files[j].size })
		var b strings.Builder
		fmt.Fprintf(&b, "=== Largest Files inside %s (scanned %d files) ===\n", rootDir, visited)
		lim := min(len(files), 15)
		if lim == 0 {
			b.WriteString("  (no files found)\n")
		}
		for i := 0; i < lim; i++ {
			fmt.Fprintf(&b, "  %9.2f MB  %s\n", float64(files[i].size)/(1024*1024), files[i].path)
		}
		return b.String(), "", nil

	case "pkg_cache_info":
		candidates := []struct {
			label string
			path  string
		}{
			{"pacman", "/var/cache/pacman/pkg"},
			{"apt", "/var/cache/apt/archives"},
			{"dnf", "/var/cache/dnf"},
		}
		var b strings.Builder
		b.WriteString("=== Package Manager Cache Usage (Read-Only) ===\n")
		foundAny := false
		for _, c := range candidates {
			if fi, err := os.Stat(c.path); err == nil && fi.IsDir() {
				foundAny = true
				sz := boundedDirSize(ctx, c.path, 3, 5000)
				fmt.Fprintf(&b, "  %-8s %-28s %8.2f MB\n", c.label, c.path, float64(sz)/(1024*1024))
			}
		}
		if !foundAny {
			b.WriteString("  No standard package cache directories accessible.\n")
		}
		return b.String(), "", nil

	default:
		return "", "", fmt.Errorf("unknown builtin step: %s", name)
	}
}

func boundedDirSize(ctx context.Context, path string, maxDepth, maxFiles int) int64 {
	var total int64
	count := 0
	baseDepth := strings.Count(filepath.Clean(path), string(filepath.Separator))
	_ = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil || count >= maxFiles {
			return filepath.SkipDir
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() && strings.Count(filepath.Clean(p), string(filepath.Separator))-baseDepth > maxDepth {
			return filepath.SkipDir
		}
		if !d.IsDir() {
			if info, ierr := d.Info(); ierr == nil {
				total += info.Size()
				count++
			}
		}
		return nil
	})
	return total
}

type limitedBuffer struct {
	buf       bytes.Buffer
	limit     int64
	truncated bool
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	origLen := len(p)
	rem := l.limit - int64(l.buf.Len())
	if rem <= 0 {
		l.truncated = true
		return origLen, nil
	}
	if int64(len(p)) > rem {
		p = p[:rem]
		l.truncated = true
	}
	l.buf.Write(p)
	return origLen, nil
}

func (l *limitedBuffer) String() string {
	s := l.buf.String()
	if l.truncated {
		s += "\n... [output truncated by RS resource limit] ..."
	}
	return s
}

func gb(bytes uint64) float64 {
	return float64(bytes) / (1024 * 1024 * 1024)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
