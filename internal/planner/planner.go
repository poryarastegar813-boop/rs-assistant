package planner

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/rs-assistant/rs/internal/config"
	"github.com/rs-assistant/rs/internal/kb"
	"github.com/rs-assistant/rs/internal/nlp"
	"github.com/rs-assistant/rs/internal/osadapter"
	"github.com/rs-assistant/rs/internal/security"
)

// ExecutionStep describes a single deterministic, shell-free operation inside a Plan.
type ExecutionStep struct {
	Kind         string   `json:"kind"` // builtin | command
	BuiltinName  string   `json:"builtin_name,omitempty"`
	Bin          string   `json:"bin,omitempty"`
	Args         []string `json:"args,omitempty"`
	RequiresRoot bool     `json:"requires_root"`
	DisplayCmd   string   `json:"display_cmd"`
}

// Plan is the immutable, cryptographically hashable execution specification reviewed by the user.
type Plan struct {
	PlanID            string              `json:"plan_id"`
	PlanHash          string              `json:"plan_hash"`
	CreatedAt         string              `json:"created_at"`
	ActionID          string              `json:"action_id"`
	Language          string              `json:"language"`
	GoalEN            string              `json:"goal_en"`
	GoalFA            string              `json:"goal_fa"`
	ChangesEN         string              `json:"changes_en"`
	ChangesFA         string              `json:"changes_fa"`
	ConsequencesEN    string              `json:"consequences_en"`
	ConsequencesFA    string              `json:"consequences_fa"`
	RollbackEN        string              `json:"rollback_en"`
	RollbackFA        string              `json:"rollback_fa"`
	RiskLevel         security.RiskLevel  `json:"risk_level"`
	RequiresApproval  bool                `json:"requires_approval"`
	RequiresPhrase    bool                `json:"requires_phrase"`
	RequiresPrivilege bool                `json:"requires_privilege"`
	HardBlocked       bool                `json:"hard_blocked"`
	BlockReasonEN     string              `json:"block_reason_en,omitempty"`
	BlockReasonFA     string              `json:"block_reason_fa,omitempty"`
	Ambiguous         bool                `json:"ambiguous"`
	AmbiguityEN       string              `json:"ambiguity_en,omitempty"`
	AmbiguityFA       string              `json:"ambiguity_fa,omitempty"`
	AffectedPaths     []string            `json:"affected_paths,omitempty"`
	Params            map[string]string   `json:"params"`
	Steps             []ExecutionStep     `json:"steps"`
	DistroID          string              `json:"distro_id"`
	PackageManager    string              `json:"package_manager"`
	KBMatches         []kb.ErrorSignature `json:"kb_matches,omitempty"`
	LLMExplanationEN  string              `json:"llm_explanation_en,omitempty"`
	LLMExplanationFA  string              `json:"llm_explanation_fa,omitempty"`
	Notes             []string            `json:"notes,omitempty"`
	ApprovalToken     *security.ApprovalToken `json:"approval_token,omitempty"`
}

// AllowedActions returns the immutable allowlist of executable action IDs.
func AllowedActions() []string {
	return []string{
		"pkg.install",
		"pkg.remove",
		"pkg.unused.detect",
		"file.find",
		"disk.usage",
		"net.wifi.diagnose",
		"sys.hardware.info",
		"sys.os.info",
		"service.status",
		"service.restart",
		"log.error.analyze",
		"file.backup_and_write",
	}
}

// IsAllowedAction verifies membership in the immutable action registry.
func IsAllowedAction(id string) bool {
	for _, a := range AllowedActions() {
		if a == id {
			return true
		}
	}
	return false
}

// BuildPlan transforms a validated intent + live OS context + security policy into a tamper-evident Plan.
func BuildPlan(cfg *config.Config, sysCtx osadapter.SystemContext, kbStore *kb.Store, intent nlp.IntentResult, tokens *security.TokenManager) Plan {
	idBuf := make([]byte, 8)
	_, _ = rand.Read(idBuf)

	p := Plan{
		PlanID:         "rs-" + hex.EncodeToString(idBuf),
		CreatedAt:      time.Now().UTC().Format(time.RFC3339),
		ActionID:       intent.ActionID,
		Language:       intent.Language,
		Params:         copyParams(intent.Params),
		DistroID:       sysCtx.DistroID,
		PackageManager: sysCtx.PackageManager,
		RiskLevel:      security.RiskReadOnly,
		Steps:          []ExecutionStep{},
	}

	if intent.Ambiguous || intent.ActionID == "" || intent.ActionID == "unknown" {
		p.Ambiguous = true
		p.AmbiguityEN = firstNonEmpty(intent.AmbiguityReasonEN, "Could not determine a safe, unambiguous action. Please clarify your request.")
		p.AmbiguityFA = firstNonEmpty(intent.AmbiguityReasonFA, "هدف درخواست به‌طور دقیق و بدون ابهام مشخص نیست. لطفاً جزئیات بیشتری وارد کنید.")
		p.finalizeHash()
		return p
	}

	if !IsAllowedAction(intent.ActionID) {
		return hardBlock(p,
			fmt.Sprintf("Action %q is not in RS immutable allowlist.", intent.ActionID),
			fmt.Sprintf("عملیات %q در فهرست مجاز RS وجود ندارد.", intent.ActionID))
	}

	doc, hasDoc := kbStore.GetAction(intent.ActionID)
	if hasDoc {
		p.GoalEN = doc.TitleEN
		p.GoalFA = doc.TitleFA
		p.RollbackEN = doc.RollbackEN
		p.RollbackFA = doc.RollbackFA
	}

	guard := security.NewPathGuard(cfg.Security.AllowedRoots)

	switch intent.ActionID {
	case "pkg.install":
		pkg := strings.TrimSpace(p.Params["package"])
		if err := security.ValidatePackageName(pkg); err != nil {
			return hardBlock(p, err.Error(), "نام بسته نامعتبر یا ناامن است.")
		}
		bin, args, reqRoot, ok := sysCtx.Profile.ResolveCommand("pkg_install", map[string]string{"package": pkg})
		if !ok {
			return hardBlock(p,
				fmt.Sprintf("No package install mapping configured for distro %q.", sysCtx.DistroID),
				fmt.Sprintf("پروفایل نصب بسته برای توزیع %q تعریف نشده است.", sysCtx.DistroID))
		}
		if err := security.CheckHardBlockArgv(bin, args); err != nil {
			return hardBlock(p, err.Error(), "دستور پیشنهادی توسط سیاست امنیتی مسدود شد.")
		}
		p.RiskLevel = security.RiskMedium
		p.RequiresApproval = true
		p.RequiresPrivilege = reqRoot && !sysCtx.IsRoot
		p.GoalEN = fmt.Sprintf("Install package '%s' via %s", pkg, sysCtx.PackageManager)
		p.GoalFA = fmt.Sprintf("نصب بسته «%s» با مدیر بسته %s", pkg, sysCtx.PackageManager)
		p.ChangesEN = fmt.Sprintf("Downloads and installs package '%s' and its dependencies into system package directories.", pkg)
		p.ChangesFA = fmt.Sprintf("بسته «%s» و وابستگی‌های آن را در مسیرهای سیستمی نصب می‌کند.", pkg)
		p.ConsequencesEN = "Modifies system packages and consumes disk space."
		p.ConsequencesFA = "بسته‌های سیستم تغییر می‌کنند و فضای دیسک مصرف می‌شود."
		p.AffectedPaths = []string{"/usr", "/var/cache/" + sysCtx.PackageManager}
		p.Steps = []ExecutionStep{{
			Kind: "command", Bin: bin, Args: args, RequiresRoot: reqRoot,
			DisplayCmd: formatCmd(bin, args, reqRoot && !sysCtx.IsRoot),
		}}
		if p.RequiresPrivilege && !cfg.Security.AllowPrivilegeAction {
			p.Notes = append(p.Notes, "Elevated execution is disabled in RS security settings. You may enable it or run the displayed command manually with sudo.")
		}

	case "pkg.remove":
		pkg := strings.TrimSpace(p.Params["package"])
		if err := security.ValidatePackageName(pkg); err != nil {
			return hardBlock(p, err.Error(), "نام بسته نامعتبر یا ناامن است.")
		}
		// Prevent accidental removal of critical core system packages.
		criticalPkgs := map[string]bool{
			"linux": true, "glibc": true, "systemd": true, "pacman": true, "apt": true,
			"dpkg": true, "base": true, "bash": true, "coreutils": true, "openssl": true, "sudo": true,
		}
		if criticalPkgs[strings.ToLower(pkg)] {
			return hardBlock(p,
				fmt.Sprintf("Removing critical system package %q is unconditionally forbidden.", pkg),
				fmt.Sprintf("حذف بسته حیاتی سیستم «%s» به‌طور کامل مسدود شده است.", pkg))
		}
		bin, args, reqRoot, ok := sysCtx.Profile.ResolveCommand("pkg_remove", map[string]string{"package": pkg})
		if !ok {
			return hardBlock(p, "No package remove mapping for this distro.", "پروفایل حذف بسته برای این توزیع موجود نیست.")
		}
		if err := security.CheckHardBlockArgv(bin, args); err != nil {
			return hardBlock(p, err.Error(), "دستور توسط سیاست امنیتی مسدود شد.")
		}
		p.RiskLevel = security.RiskHigh
		p.RequiresApproval = true
		p.RequiresPhrase = true
		p.RequiresPrivilege = reqRoot && !sysCtx.IsRoot
		p.GoalEN = fmt.Sprintf("Remove package '%s' via %s", pkg, sysCtx.PackageManager)
		p.GoalFA = fmt.Sprintf("حذف بسته «%s» با مدیر بسته %s", pkg, sysCtx.PackageManager)
		p.ChangesEN = fmt.Sprintf("Uninstalls package '%s' (and unused dependencies on Arch).", pkg)
		p.ChangesFA = fmt.Sprintf("بسته «%s» را از سیستم حذف می‌کند.", pkg)
		p.ConsequencesEN = "Dependent apps or configs may stop working. High-risk typed confirmation required."
		p.ConsequencesFA = "برنامه‌های وابسته ممکن است از کار بیفتند. نیازمند تأیید متنی صریح است."
		p.Steps = []ExecutionStep{{
			Kind: "command", Bin: bin, Args: args, RequiresRoot: reqRoot,
			DisplayCmd: formatCmd(bin, args, reqRoot && !sysCtx.IsRoot),
		}}

	case "pkg.unused.detect":
		bin, args, reqRoot, ok := sysCtx.Profile.ResolveCommand("pkg_unused_list", map[string]string{})
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (read-only package query)."
		p.ChangesFA = "بدون تغییر (فقط خواندن فهرست بسته‌ها)."
		p.ConsequencesEN = "Safe inspection; no packages will be removed."
		p.ConsequencesFA = "بررسی امن؛ هیچ بسته‌ای حذف نمی‌شود."
		if ok {
			p.Steps = []ExecutionStep{{
				Kind: "command", Bin: bin, Args: args, RequiresRoot: reqRoot,
				DisplayCmd: formatCmd(bin, args, false),
			}}
		} else {
			p.Steps = []ExecutionStep{{
				Kind: "builtin", BuiltinName: "pkg_unused_fallback",
				DisplayCmd: "rs builtin pkg.unused.detect",
			}}
		}

	case "file.find":
		pat := strings.TrimSpace(p.Params["pattern"])
		if err := security.ValidateSearchPattern(pat); err != nil {
			return hardBlock(p, err.Error(), "الگوی جستجوی فایل ناامن یا دارای کاراکترهای غیرمجاز است.")
		}
		searchRoot := p.Params["search_root"]
		if driveHint := p.Params["drive_hint"]; driveHint != "" {
			resolved, cands, note := osadapter.ResolveDriveHint(sysCtx.Mounts, driveHint, sysCtx.HomeDir)
			p.Notes = append(p.Notes, note)
			if resolved != "" {
				searchRoot = resolved
			} else if len(cands) > 1 {
				p.Ambiguous = true
				p.AmbiguityEN = fmt.Sprintf("Drive %s: maps to multiple possible mount points: %s. Please specify the exact Linux path.", driveHint, strings.Join(cands, ", "))
				p.AmbiguityFA = fmt.Sprintf("درایو %s: می‌تواند معادل چند مسیر لینوکسی باشد (%s). لطفاً مسیر دقیق را مشخص کنید.", driveHint, strings.Join(cands, "، "))
				p.finalizeHash()
				return p
			} else if len(cands) == 1 {
				searchRoot = cands[0]
			}
		}
		if searchRoot == "" {
			searchRoot = sysCtx.HomeDir
			if _, _, err := guard.ValidatePath(searchRoot, false); err != nil && len(cfg.Security.AllowedRoots) > 0 {
				searchRoot = cfg.Security.AllowedRoots[0]
			}
		}
		rootDir, rel, err := guard.ValidatePath(searchRoot, false)
		if err != nil {
			return hardBlock(p, err.Error(), "مسیر جستجو خارج از محدوده مجاز یا محافظت‌شده است.")
		}
		target := filepath.Join(rootDir, rel)
		p.Params["resolved_root"] = target
		p.RiskLevel = security.RiskReadOnly
		p.AffectedPaths = []string{target}
		p.GoalEN = fmt.Sprintf("Find '%s' inside %s", pat, target)
		p.GoalFA = fmt.Sprintf("جستجوی فایل «%s» در مسیر %s", pat, target)
		p.ChangesEN = "None (bounded, symlink-safe read-only walk)."
		p.ChangesFA = "بدون تغییر (پیمایش فقط‌خواندنی و ایمن)."
		p.ConsequencesEN = "Reads directory entries only; max depth 8 and capped results."
		p.ConsequencesFA = "فقط نام فایل‌ها بررسی می‌شود؛ محدودیت عمق و تعداد نتایج فعال است."
		p.Steps = []ExecutionStep{{
			Kind: "builtin", BuiltinName: "file_find",
			DisplayCmd: fmt.Sprintf("rs builtin file.find --root %s --pattern %s", target, pat),
		}}

	case "disk.usage":
		target := p.Params["path"]
		if target == "" {
			target = sysCtx.HomeDir
		}
		if rootDir, rel, err := guard.ValidatePath(target, false); err == nil {
			target = filepath.Join(rootDir, rel)
		} else {
			target = sysCtx.HomeDir
		}
		p.Params["resolved_path"] = target
		p.RiskLevel = security.RiskReadOnly
		p.AffectedPaths = []string{target}
		p.ChangesEN = "None (reads filesystem stats & directory sizes)."
		p.ChangesFA = "بدون تغییر (فقط بررسی فضای دیسک)."
		p.ConsequencesEN = "Safe read-only operation."
		p.ConsequencesFA = "عملیات امن و فقط‌خواندنی."
		p.Steps = []ExecutionStep{{
			Kind: "builtin", BuiltinName: "disk_usage",
			DisplayCmd: fmt.Sprintf("rs builtin disk.usage --path %s", target),
		}}

	case "net.wifi.diagnose":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (read-only wireless/network inspection)."
		p.ChangesFA = "بدون تغییر (بررسی فقط‌خواندنی شبکه و وای‌فای)."
		p.ConsequencesEN = "Safe diagnostic check."
		p.ConsequencesFA = "عملیات تشخیصی امن."
		p.Steps = []ExecutionStep{{
			Kind: "builtin", BuiltinName: "wifi_diagnose",
			DisplayCmd: "rs builtin net.wifi.diagnose",
		}}

	case "sys.hardware.info":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (reads /proc and filesystem stats)."
		p.ChangesFA = "بدون تغییر (خواندن اطلاعات از /proc)."
		p.ConsequencesEN = "Safe read-only operation."
		p.ConsequencesFA = "عملیات امن و فقط‌خواندنی."
		p.Steps = []ExecutionStep{{
			Kind: "builtin", BuiltinName: "hardware_info",
			DisplayCmd: "rs builtin sys.hardware.info",
		}}

	case "sys.os.info":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (reads /etc/os-release and runtime info)."
		p.ChangesFA = "بدون تغییر (خواندن مشخصات سیستم‌عامل)."
		p.ConsequencesEN = "Safe read-only operation."
		p.ConsequencesFA = "عملیات امن و فقط‌خواندنی."
		p.Steps = []ExecutionStep{{
			Kind: "builtin", BuiltinName: "os_info",
			DisplayCmd: "rs builtin sys.os.info",
		}}

	case "service.status":
		svc := strings.TrimSpace(p.Params["service"])
		if err := security.ValidateServiceName(svc); err != nil {
			return hardBlock(p, err.Error(), "نام سرویس نامعتبر است.")
		}
		bin, args, reqRoot, ok := sysCtx.Profile.ResolveCommand("service_status", map[string]string{"service": svc})
		if !ok {
			return hardBlock(p, "Service inspection not supported on this distro profile.", "بررسی سرویس در این پروفایل پشتیبانی نمی‌شود.")
		}
		p.RiskLevel = security.RiskReadOnly
		p.GoalEN = fmt.Sprintf("Inspect status of service '%s'", svc)
		p.GoalFA = fmt.Sprintf("بررسی وضعیت سرویس «%s»", svc)
		p.ChangesEN = "None (read-only status query)."
		p.ChangesFA = "بدون تغییر (فقط‌خواندنی)."
		p.Steps = []ExecutionStep{{
			Kind: "command", Bin: bin, Args: args, RequiresRoot: reqRoot,
			DisplayCmd: formatCmd(bin, args, false),
		}}

	case "service.restart":
		svc := strings.TrimSpace(p.Params["service"])
		if err := security.ValidateServiceName(svc); err != nil {
			return hardBlock(p, err.Error(), "نام سرویس نامعتبر است.")
		}
		// Never allow restarting security/display-critical units automatically without strict block.
		forbiddenSvc := map[string]bool{"firewalld": true, "ufw": true, "nftables": true, "iptables": true}
		if forbiddenSvc[strings.ToLower(svc)] {
			return hardBlock(p,
				fmt.Sprintf("Manipulating security firewall unit %q is blocked by policy.", svc),
				fmt.Sprintf("تغییر سرویس امنیتی فایروال «%s» مسدود است.", svc))
		}
		bin, args, reqRoot, ok := sysCtx.Profile.ResolveCommand("service_restart", map[string]string{"service": svc})
		if !ok {
			return hardBlock(p, "Service restart not supported on this distro profile.", "راه‌اندازی مجدد سرویس پشتیبانی نمی‌شود.")
		}
		p.RiskLevel = security.RiskMedium
		p.RequiresApproval = true
		p.RequiresPrivilege = reqRoot && !sysCtx.IsRoot
		p.GoalEN = fmt.Sprintf("Restart service '%s'", svc)
		p.GoalFA = fmt.Sprintf("راه‌اندازی مجدد سرویس «%s»", svc)
		p.ChangesEN = fmt.Sprintf("Restarts systemd unit '%s'. Active connections using it may briefly drop.", svc)
		p.ChangesFA = fmt.Sprintf("سرویس «%s» مجدداً راه‌اندازی می‌شود و اتصالات فعال ممکن است لحظه‌ای قطع شوند.", svc)
		p.Steps = []ExecutionStep{{
			Kind: "command", Bin: bin, Args: args, RequiresRoot: reqRoot,
			DisplayCmd: formatCmd(bin, args, reqRoot && !sysCtx.IsRoot),
		}}

	case "log.error.analyze":
		errText := p.Params["error_text"]
		matches := kbStore.MatchError(errText, sysCtx.DistroID)
		p.KBMatches = matches
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (offline KB matching + sanitized analysis)."
		p.ChangesFA = "بدون تغییر (تحلیل فقط‌خواندنی بر اساس پایگاه دانش آفلاین)."
		p.ConsequencesEN = "Safe read-only analysis; secrets redacted before analysis."
		p.ConsequencesFA = "تحلیل امن؛ اطلاعات محرمانه پیش از بررسی پنهان می‌شوند."
		p.Steps = []ExecutionStep{{
			Kind: "builtin", BuiltinName: "error_analyze",
			DisplayCmd: "rs builtin log.error.analyze",
		}}

	case "file.backup_and_write":
		target := strings.TrimSpace(p.Params["path"])
		if _, exists := p.Params["content"]; !exists {
			return hardBlock(p, "Missing file content parameter.", "محتوای فایل مشخص نشده است.")
		}
		rootDir, rel, err := guard.ValidatePath(target, true)
		if err != nil {
			return hardBlock(p, err.Error(), "مسیر نوشتن فایل خارج از محدوده مجاز یا محافظت‌شده است.")
		}
		resolved := filepath.Join(rootDir, rel)
		p.Params["resolved_path"] = resolved
		p.RiskLevel = security.RiskLow
		p.RequiresApproval = true
		p.AffectedPaths = []string{resolved}
		p.GoalEN = fmt.Sprintf("Safely write %s (with rollback backup)", resolved)
		p.GoalFA = fmt.Sprintf("نوشتن ایمن فایل %s همراه با نسخه پشتیبان", resolved)
		p.ChangesEN = "Saves SHA-256 verified backup snapshot, then updates file contents."
		p.ChangesFA = "ابتدا نسخه پشتیبان تأییدشده ذخیره شده و سپس فایل به‌روزرسانی می‌شود."
		p.Steps = []ExecutionStep{{
			Kind: "builtin", BuiltinName: "file_backup_write",
			DisplayCmd: fmt.Sprintf("rs builtin file.backup_and_write --path %s", resolved),
		}}
	}

	// Paranoid profile requires explicit confirmation even for read-only actions.
	if cfg.Security.Profile == config.ProfileParanoid && !p.HardBlocked {
		p.RequiresApproval = true
	}

	p.finalizeHash()
	if p.RequiresApproval && !p.HardBlocked && !p.Ambiguous && tokens != nil {
		if tok, err := tokens.Issue(p.PlanID, p.PlanHash); err == nil {
			p.ApprovalToken = &tok
		}
	}
	return p
}

func (p *Plan) finalizeHash() {
	hashInput := struct {
		PlanID         string            `json:"plan_id"`
		ActionID       string            `json:"action_id"`
		RiskLevel      security.RiskLevel `json:"risk_level"`
		Params         map[string]string `json:"params"`
		Steps          []ExecutionStep   `json:"steps"`
		RequiresPriv   bool              `json:"requires_privilege"`
		RequiresPhrase bool              `json:"requires_phrase"`
	}{
		PlanID:         p.PlanID,
		ActionID:       p.ActionID,
		RiskLevel:      p.RiskLevel,
		Params:         p.Params,
		Steps:          p.Steps,
		RequiresPriv:   p.RequiresPrivilege,
		RequiresPhrase: p.RequiresPhrase,
	}
	raw, _ := json.Marshal(hashInput)
	sum := sha256.Sum256(raw)
	p.PlanHash = hex.EncodeToString(sum[:])
}

func hardBlock(p Plan, reasonEN, reasonFA string) Plan {
	p.HardBlocked = true
	p.RiskLevel = security.RiskCritical
	p.RequiresApproval = false
	p.BlockReasonEN = reasonEN
	p.BlockReasonFA = reasonFA
	p.Steps = nil
	p.finalizeHash()
	return p
}

func formatCmd(bin string, args []string, showSudo bool) string {
	parts := make([]string, 0, len(args)+2)
	if showSudo {
		parts = append(parts, "sudo")
	}
	parts = append(parts, bin)
	parts = append(parts, args...)
	return strings.Join(parts, " ")
}

func copyParams(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
