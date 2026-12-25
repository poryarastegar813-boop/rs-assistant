package executor

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/rs-assistant/rs/internal/planner"
)

// TerminalLaunchResult describes the spawned compact terminal emulator window.
type TerminalLaunchResult struct {
	App string
	PID int
}

type termCandidate struct {
	bin  string
	args func(title, scriptPath string) []string
}

// compactTerminalCandidates lists supported Linux & WSL2 terminal emulators
// configured with a compact, comfortable window size (~96x28).
var compactTerminalCandidates = []termCandidate{
	{
		bin: "kitty",
		args: func(title, script string) []string {
			return []string{"--title", title, "-o", "initial_window_width=920", "-o", "initial_window_height=560", "bash", script}
		},
	},
	{
		bin: "alacritty",
		args: func(title, script string) []string {
			return []string{"--title", title, "-o", "window.dimensions.columns=96", "-o", "window.dimensions.lines=28", "-e", "bash", script}
		},
	},
	{
		bin: "konsole",
		args: func(title, script string) []string {
			return []string{"--separate", "-p", "tabtitle=" + title, "-p", "TerminalColumns=96", "-p", "TerminalRows=28", "-e", "bash", script}
		},
	},
	{
		bin: "gnome-terminal",
		args: func(title, script string) []string {
			return []string{"--title=" + title, "--geometry=96x28", "--", "bash", script}
		},
	},
	{
		bin: "xfce4-terminal",
		args: func(title, script string) []string {
			return []string{"--title=" + title, "--geometry=96x28", "-e", "bash " + shellQuote(script)}
		},
	},
	{
		bin: "wezterm",
		args: func(title, script string) []string {
			return []string{"start", "--", "bash", script}
		},
	},
	{
		bin: "foot",
		args: func(title, script string) []string {
			return []string{"--title=" + title, "--window-size-chars=96x28", "bash", script}
		},
	},
	{
		bin: "tilix",
		args: func(title, script string) []string {
			return []string{"--title=" + title, "--geometry=96x28", "-e", "bash " + shellQuote(script)}
		},
	},
	{
		bin: "mate-terminal",
		args: func(title, script string) []string {
			return []string{"--title=" + title, "--geometry=96x28", "--", "bash", script}
		},
	},
	{
		bin: "lxterminal",
		args: func(title, script string) []string {
			return []string{"--title=" + title, "--geometry=96x28", "-e", "bash " + shellQuote(script)}
		},
	},
	{
		bin: "xterm",
		args: func(title, script string) []string {
			return []string{"-title", title, "-geometry", "96x28", "-e", "bash", script}
		},
	},
}

// ShellQuote safely single-quotes an argument for POSIX shells.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}

// buildTerminalScript generates a self-cleaning 0700 runner script displaying the
// exact approved command, running it interactively, and waiting for Enter before closing.
func buildTerminalScript(plan planner.Plan, isRoot bool) string {
	var b strings.Builder
	b.WriteString("#!/usr/bin/env bash\n")
	b.WriteString("trap 'rm -f \"$0\"' EXIT\n")
	b.WriteString("clear\n")
	b.WriteString(`printf '\033[1;36m━━━ RS Terminal ━━━\033[0m\n'`)
	fmt.Fprintf(&b, "printf 'Plan:    %%s\\n' %s\n", shellQuote(plan.PlanID))
	goal := plan.GoalEN
	if goal == "" {
		goal = plan.ActionID
	}
	fmt.Fprintf(&b, "printf 'Task:    %%s\\n' %s\n", shellQuote(goal))
	b.WriteString("printf '\\033[2m────────────────────────────────────────────────────────────\\033[0m\\n\\n'\n")

	b.WriteString("RC=0\n")
	for _, step := range plan.Steps {
		if step.Kind != "command" {
			continue
		}
		var parts []string
		if step.RequiresRoot && !isRoot {
			parts = append(parts, "sudo")
		}
		parts = append(parts, shellQuote(step.Bin))
		for _, a := range step.Args {
			parts = append(parts, shellQuote(a))
		}
		cmdLine := strings.Join(parts, " ")
		fmt.Fprintf(&b, "printf '\\033[1;33m$ %%s\\033[0m\\n\\n' %s\n", shellQuote(step.DisplayCmd))
		fmt.Fprintf(&b, "%s\n", cmdLine)
		b.WriteString("RC=$?\n")
		b.WriteString("if [ \"$RC\" -ne 0 ]; then\n  break\nfi\n")
	}

	b.WriteString("printf '\\n\\033[2m────────────────────────────────────────────────────────────\\033[0m\\n'\n")
	b.WriteString("if [ \"$RC\" -eq 0 ]; then\n")
	b.WriteString("  printf '\\033[1;32m✓ Completed successfully (exit 0)\\033[0m\\n'\n")
	b.WriteString("else\n")
	b.WriteString("  printf '\\033[1;31m✗ Finished with exit code %d\\033[0m\\n' \"$RC\"\n")
	b.WriteString("fi\n")
	b.WriteString("printf '\\n'\n")
	b.WriteString("read -r -p 'Press Enter to close this window...' _\n")
	b.WriteString("exit \"$RC\"\n")
	return b.String()
}

// LaunchTerminalForPlan spawns a compact real terminal window executing an approved command plan.
func LaunchTerminalForPlan(plan planner.Plan) (TerminalLaunchResult, error) {
	hasCmd := false
	for _, s := range plan.Steps {
		if s.Kind == "command" {
			hasCmd = true
			break
		}
	}
	if !hasCmd {
		return TerminalLaunchResult{}, fmt.Errorf("plan has no external command step to run in a terminal")
	}

	scriptBody := buildTerminalScript(plan, os.Geteuid() == 0)
	f, err := os.CreateTemp("", "rs-run-*.sh")
	if err != nil {
		return TerminalLaunchResult{}, fmt.Errorf("create temp runner script: %w", err)
	}
	scriptPath := f.Name()
	if _, err := f.WriteString(scriptBody); err != nil {
		_ = f.Close()
		_ = os.Remove(scriptPath)
		return TerminalLaunchResult{}, err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(scriptPath)
		return TerminalLaunchResult{}, err
	}
	_ = os.Chmod(scriptPath, 0o700)

	title := "RS — " + plan.ActionID
	hasGUI := os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""

	if hasGUI {
		for _, cand := range compactTerminalCandidates {
			path, err := exec.LookPath(cand.bin)
			if err != nil {
				continue
			}
			cmd := exec.Command(path, cand.args(title, scriptPath)...)
			if err := cmd.Start(); err == nil {
				return TerminalLaunchResult{App: cand.bin, PID: cmd.Process.Pid}, nil
			}
		}
	}

	// WSL2 fallback: spawn Windows Terminal (wt.exe) launching the script inside the current distro.
	if wtPath, err := exec.LookPath("wt.exe"); err == nil {
		distro := os.Getenv("WSL_DISTRO_NAME")
		var wtArgs []string
		if distro != "" {
			wtArgs = []string{"-w", "new", "--title", title, "wsl.exe", "-d", distro, "--", "bash", scriptPath}
		} else {
			wtArgs = []string{"-w", "new", "--title", title, "wsl.exe", "--", "bash", scriptPath}
		}
		cmd := exec.Command(wtPath, wtArgs...)
		if err := cmd.Start(); err == nil {
			return TerminalLaunchResult{App: "wt.exe", PID: cmd.Process.Pid}, nil
		}
	}

	_ = os.Remove(scriptPath)
	return TerminalLaunchResult{}, fmt.Errorf("no graphical terminal emulator found (set DISPLAY/WAYLAND_DISPLAY or install kitty/alacritty/konsole/gnome-terminal/xterm)")
}
