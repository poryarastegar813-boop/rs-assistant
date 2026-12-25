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
	PlanID            string                  `json:"plan_id"`
	PlanHash          string                  `json:"plan_hash"`
	CreatedAt         string                  `json:"created_at"`
	ActionID          string                  `json:"action_id"`
	Language          string                  `json:"language"`
	GoalEN            string                  `json:"goal_en"`
	GoalFA            string                  `json:"goal_fa"`
	ChangesEN         string                  `json:"changes_en"`
	ChangesFA         string                  `json:"changes_fa"`
	ConsequencesEN    string                  `json:"consequences_en"`
	ConsequencesFA    string                  `json:"consequences_fa"`
	RollbackEN        string                  `json:"rollback_en"`
	RollbackFA        string                  `json:"rollback_fa"`
	RiskLevel         security.RiskLevel      `json:"risk_level"`
	RequiresApproval  bool                    `json:"requires_approval"`
	RequiresPhrase    bool                    `json:"requires_phrase"`
	RequiresPrivilege bool                    `json:"requires_privilege"`
	HardBlocked       bool                    `json:"hard_blocked"`
	BlockReasonEN     string                  `json:"block_reason_en,omitempty"`
	BlockReasonFA     string                  `json:"block_reason_fa,omitempty"`
	Ambiguous         bool                    `json:"ambiguous"`
	AmbiguityEN       string                  `json:"ambiguity_en,omitempty"`
	AmbiguityFA       string                  `json:"ambiguity_fa,omitempty"`
	AffectedPaths     []string                `json:"affected_paths,omitempty"`
	Params            map[string]string       `json:"params"`
	Steps             []ExecutionStep         `json:"steps"`
	DistroID          string                  `json:"distro_id"`
	PackageManager    string                  `json:"package_manager"`
	KBMatches         []kb.ErrorSignature     `json:"kb_matches,omitempty"`
	LLMExplanationEN  string                  `json:"llm_explanation_en,omitempty"`
	LLMExplanationFA  string                  `json:"llm_explanation_fa,omitempty"`
	Notes             []string                `json:"notes,omitempty"`
	ApprovalToken     *security.ApprovalToken `json:"approval_token,omitempty"`
}

// AllowedActions returns the immutable allowlist of executable action IDs.
func AllowedActions() []string {
	return []string{
		"pkg.install",
		"pkg.remove",
		"pkg.search",
		"pkg.info",
		"pkg.updates.check",
		"pkg.unused.detect",
		"file.find",
		"file.read",
		"file.backup_and_write",
		"file.delete",
		"dir.list",
		"disk.usage",
		"process.top",
		"net.wifi.diagnose",
		"net.ports",
		"net.ping",
		"sys.hardware.info",
		"sys.os.info",
		"sys.logs.errors",
		"sys.power.info",
		"service.list",
		"service.status",
		"service.restart",
		"log.error.analyze",
		"sys.security.audit",
		"sys.startup.info",
		"net.dns.check",
		"net.connections",
		"storage.largest",
		"pkg.cache.info",
		"ai.chat",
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

	if doc, hasDoc := kbStore.GetAction(intent.ActionID); hasDoc {
		p.GoalEN = doc.TitleEN
		p.GoalFA = doc.TitleFA
		p.RollbackEN = doc.RollbackEN
		p.RollbackFA = doc.RollbackFA
	}

	guard := security.NewPathGuard(cfg.Security.AllowedRoots)

	switch intent.ActionID {
	case "ai.chat":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (local offline AI response grounded in live OS context & KB)."
		p.ChangesFA = "بدون تغییر (پاسخ گفت‌وگومحور مدل محلی آفلاین بر اساس اطلاعات زنده سیستم)."
		p.ConsequencesEN = "Read-only conversation; no system commands are executed."
		p.ConsequencesFA = "فقط گفت‌وگو؛ هیچ دستوری روی سیستم اجرا نمی‌شود."
		p.Steps = nil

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
			p.Notes = append(p.Notes, "Elevated execution is disabled in RS Security Settings. Enable it or run the displayed command manually with sudo.")
		}

	case "pkg.remove":
		pkg := strings.TrimSpace(p.Params["package"])
		if err := security.ValidatePackageName(pkg); err != nil {
			return hardBlock(p, err.Error(), "نام بسته نامعتبر یا ناامن است.")
		}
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
		p.RequiresPhrase = cfg.Security.RequirePhraseHighRisk || cfg.Security.Profile == config.ProfileParanoid
		p.RequiresPrivilege = reqRoot && !sysCtx.IsRoot
		p.GoalEN = fmt.Sprintf("Remove package '%s' via %s", pkg, sysCtx.PackageManager)
		p.GoalFA = fmt.Sprintf("حذف بسته «%s» با مدیر بسته %s", pkg, sysCtx.PackageManager)
		p.ChangesEN = fmt.Sprintf("Uninstalls package '%s' (and unused dependencies on Arch).", pkg)
		p.ChangesFA = fmt.Sprintf("بسته «%s» را از سیستم حذف می‌کند.", pkg)
		p.ConsequencesEN = "Dependent apps or configs may stop working. Please confirm before running."
		p.ConsequencesFA = "برنامه‌های وابسته ممکن است از کار بیفتند. پیش از اجرا تأیید کنید."
		p.Steps = []ExecutionStep{{
			Kind: "command", Bin: bin, Args: args, RequiresRoot: reqRoot,
			DisplayCmd: formatCmd(bin, args, reqRoot && !sysCtx.IsRoot),
		}}

	case "pkg.search":
		pkg := strings.TrimSpace(p.Params["package"])
		if err := security.ValidatePackageName(pkg); err != nil {
			return hardBlock(p, err.Error(), "عبارت جستجوی بسته نامعتبر است.")
		}
		bin, args, _, ok := sysCtx.Profile.ResolveCommand("pkg_search", map[string]string{"package": pkg})
		if !ok {
			return hardBlock(p, "No package search mapping for this distro.", "پروفایل جستجوی بسته برای این توزیع تعریف نشده است.")
		}
		p.RiskLevel = security.RiskReadOnly
		p.GoalEN = fmt.Sprintf("Search repository packages for '%s'", pkg)
		p.GoalFA = fmt.Sprintf("جستجوی بسته‌های مرتبط با «%s»", pkg)
		p.ChangesEN = "None (read-only package repository search)."
		p.ChangesFA = "بدون تغییر (فقط جستجو در مخازن)."
		p.Steps = []ExecutionStep{{
			Kind: "command", Bin: bin, Args: args, RequiresRoot: false,
			DisplayCmd: formatCmd(bin, args, false),
		}}

	case "pkg.info":
		pkg := strings.TrimSpace(p.Params["package"])
		if err := security.ValidatePackageName(pkg); err != nil {
			return hardBlock(p, err.Error(), "نام بسته نامعتبر است.")
		}
		bin, args, _, ok := sysCtx.Profile.ResolveCommand("pkg_info", map[string]string{"package": pkg})
		if !ok {
			return hardBlock(p, "No package info mapping for this distro.", "پروفایل مشاهده اطلاعات بسته تعریف نشده است.")
		}
		p.RiskLevel = security.RiskReadOnly
		p.GoalEN = fmt.Sprintf("Inspect package details for '%s'", pkg)
		p.GoalFA = fmt.Sprintf("مشاهده جزئیات بسته «%s»", pkg)
		p.ChangesEN = "None (read-only package metadata)."
		p.ChangesFA = "بدون تغییر (فقط خواندن مشخصات بسته)."
		p.Steps = []ExecutionStep{{
			Kind: "command", Bin: bin, Args: args, RequiresRoot: false,
			DisplayCmd: formatCmd(bin, args, false),
		}}

	case "pkg.updates.check":
		bin, args, _, ok := sysCtx.Profile.ResolveCommand("pkg_updates_check", map[string]string{})
		if !ok {
			return hardBlock(p, "No update-check command configured for this distro.", "دستور بررسی آپدیت برای این توزیع تعریف نشده است.")
		}
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (checks pending updates without installing)."
		p.ChangesFA = "بدون تغییر (فقط فهرست آپدیت‌های موجود)."
		p.Steps = []ExecutionStep{{
			Kind: "command", Bin: bin, Args: args, RequiresRoot: false,
			DisplayCmd: formatCmd(bin, args, false),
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
			p.Steps = []ExecutionStep{{Kind: "builtin", BuiltinName: "pkg_unused_fallback", DisplayCmd: "rs builtin pkg.unused.detect"}}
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
		searchRoot = resolveSafeDefaultRoot(cfg, sysCtx, guard, searchRoot)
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
		p.Steps = []ExecutionStep{{
			Kind: "builtin", BuiltinName: "file_find",
			DisplayCmd: fmt.Sprintf("rs builtin file.find --root %s --pattern %s", target, pat),
		}}

	case "file.read":
		target := strings.TrimSpace(p.Params["path"])
		if target == "" {
			p.Ambiguous = true
			p.AmbiguityEN = "Please specify the file path to read."
			p.AmbiguityFA = "مسیر فایل مورد نظر برای خواندن مشخص نشده است."
			p.finalizeHash()
			return p
		}
		target = expandHome(target, sysCtx.HomeDir)
		if !filepath.IsAbs(target) {
			target = filepath.Join(resolveSafeDefaultRoot(cfg, sysCtx, guard, ""), target)
		}
		rootDir, rel, err := guard.ValidatePath(target, false)
		if err != nil {
			return hardBlock(p, err.Error(), "مسیر فایل خارج از محدوده مجاز یا محافظت‌شده است.")
		}
		resolved := filepath.Join(rootDir, rel)
		p.Params["resolved_path"] = resolved
		p.RiskLevel = security.RiskReadOnly
		p.AffectedPaths = []string{resolved}
		p.GoalEN = fmt.Sprintf("Read file %s (redacted)", resolved)
		p.GoalFA = fmt.Sprintf("خواندن امن فایل %s", resolved)
		p.ChangesEN = "None (read-only bounded preview via os.Root)."
		p.ChangesFA = "بدون تغییر (پیش‌نمایش امن و فقط‌خواندنی)."
		p.Steps = []ExecutionStep{{
			Kind: "builtin", BuiltinName: "file_read",
			DisplayCmd: fmt.Sprintf("rs builtin file.read --path %s", resolved),
		}}

	case "dir.list":
		target := strings.TrimSpace(p.Params["path"])
		target = expandHome(target, sysCtx.HomeDir)
		target = resolveSafeDefaultRoot(cfg, sysCtx, guard, target)
		rootDir, rel, err := guard.ValidatePath(target, false)
		if err != nil {
			return hardBlock(p, err.Error(), "مسیر پوشه خارج از محدوده مجاز یا محافظت‌شده است.")
		}
		resolved := filepath.Join(rootDir, rel)
		p.Params["resolved_path"] = resolved
		p.RiskLevel = security.RiskReadOnly
		p.AffectedPaths = []string{resolved}
		p.GoalEN = fmt.Sprintf("List contents of %s", resolved)
		p.GoalFA = fmt.Sprintf("نمایش محتوای پوشه %s", resolved)
		p.ChangesEN = "None (read-only directory listing)."
		p.ChangesFA = "بدون تغییر (فقط نمایش فهرست فایل‌ها)."
		p.Steps = []ExecutionStep{{
			Kind: "builtin", BuiltinName: "dir_list",
			DisplayCmd: fmt.Sprintf("rs builtin dir.list --path %s", resolved),
		}}

	case "file.backup_and_write":
		target := strings.TrimSpace(p.Params["path"])
		if _, exists := p.Params["content"]; !exists {
			return hardBlock(p, "Missing file content parameter.", "محتوای فایل مشخص نشده است.")
		}
		target = expandHome(target, sysCtx.HomeDir)
		if !filepath.IsAbs(target) {
			target = filepath.Join(resolveSafeDefaultRoot(cfg, sysCtx, guard, ""), target)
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
		p.GoalFA = fmt.Sprintf("ساخت/ویرایش ایمن فایل %s همراه با نسخه پشتیبان", resolved)
		p.ChangesEN = "Saves SHA-256 verified backup snapshot (if file exists), then writes new contents."
		p.ChangesFA = "در صورت وجود فایل، نسخه پشتیبان ذخیره شده و سپس محتوای جدید نوشته می‌شود."
		p.Steps = []ExecutionStep{{
			Kind: "builtin", BuiltinName: "file_backup_write",
			DisplayCmd: fmt.Sprintf("rs builtin file.backup_and_write --path %s", resolved),
		}}

	case "file.delete":
		target := strings.TrimSpace(p.Params["path"])
		if target == "" {
			p.Ambiguous = true
			p.AmbiguityEN = "Please specify the exact file path to delete."
			p.AmbiguityFA = "مسیر دقیق فایل مورد نظر برای حذف مشخص نشده است."
			p.finalizeHash()
			return p
		}
		target = expandHome(target, sysCtx.HomeDir)
		if !filepath.IsAbs(target) {
			target = filepath.Join(resolveSafeDefaultRoot(cfg, sysCtx, guard, ""), target)
		}
		rootDir, rel, err := guard.ValidatePath(target, true)
		if err != nil {
			return hardBlock(p, err.Error(), "حذف این مسیر توسط سیاست امنیتی مسدود است.")
		}
		resolved := filepath.Join(rootDir, rel)
		p.Params["resolved_path"] = resolved
		p.RiskLevel = security.RiskHigh
		p.RequiresApproval = true
		p.RequiresPhrase = cfg.Security.RequirePhraseHighRisk || cfg.Security.Profile == config.ProfileParanoid
		p.AffectedPaths = []string{resolved}
		p.GoalEN = fmt.Sprintf("Delete file %s (with SHA-256 rollback backup)", resolved)
		p.GoalFA = fmt.Sprintf("حذف فایل %s (همراه با نسخه پشتیبان بازیابی)", resolved)
		p.ChangesEN = "Creates a verified backup snapshot, then removes the single regular file."
		p.ChangesFA = "ابتدا نسخه پشتیبان ذخیره شده و سپس فایل حذف می‌شود."
		p.ConsequencesEN = "Creates a rollback snapshot so you can restore the file afterward."
		p.ConsequencesFA = "ابتدا نسخه پشتیبان تهیه می‌شود تا امکان بازگردانی وجود داشته باشد."
		p.Steps = []ExecutionStep{{
			Kind: "builtin", BuiltinName: "file_delete",
			DisplayCmd: fmt.Sprintf("rs builtin file.delete --path %s", resolved),
		}}

	case "disk.usage":
		target := expandHome(p.Params["path"], sysCtx.HomeDir)
		target = resolveSafeDefaultRoot(cfg, sysCtx, guard, target)
		p.Params["resolved_path"] = target
		p.RiskLevel = security.RiskReadOnly
		p.AffectedPaths = []string{target}
		p.ChangesEN = "None (reads filesystem stats & directory sizes)."
		p.ChangesFA = "بدون تغییر (فقط بررسی فضای دیسک)."
		p.Steps = []ExecutionStep{{
			Kind: "builtin", BuiltinName: "disk_usage",
			DisplayCmd: fmt.Sprintf("rs builtin disk.usage --path %s", target),
		}}

	case "process.top":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (reads live process memory stats directly from /proc)."
		p.ChangesFA = "بدون تغییر (خواندن زنده مصرف حافظه فرایندها از /proc)."
		p.Steps = []ExecutionStep{{
			Kind: "builtin", BuiltinName: "process_top",
			DisplayCmd: "rs builtin process.top --limit 15",
		}}

	case "net.wifi.diagnose":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (read-only wireless/network inspection)."
		p.ChangesFA = "بدون تغییر (بررسی فقط‌خواندنی شبکه و وای‌فای)."
		p.Steps = []ExecutionStep{{Kind: "builtin", BuiltinName: "wifi_diagnose", DisplayCmd: "rs builtin net.wifi.diagnose"}}

	case "net.ports":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (lists open listening sockets)."
		p.ChangesFA = "بدون تغییر (نمایش پورت‌های باز)."
		p.Steps = []ExecutionStep{{
			Kind: "command", Bin: "ss", Args: []string{"-tuln"}, RequiresRoot: false,
			DisplayCmd: "ss -tuln",
		}}

	case "net.ping":
		host := strings.TrimSpace(p.Params["host"])
		if host == "" {
			host = "1.1.1.1"
		}
		if err := security.ValidateHost(host); err != nil {
			return hardBlock(p, err.Error(), "آدرس هاست یا آی‌پی نامعتبر است.")
		}
		p.Params["host"] = host
		p.RiskLevel = security.RiskReadOnly
		p.GoalEN = fmt.Sprintf("Ping %s (3 packets)", host)
		p.GoalFA = fmt.Sprintf("تست اتصال (Ping) به %s (۳ بسته)", host)
		p.ChangesEN = "None (sends 3 bounded ICMP echo probes)."
		p.ChangesFA = "بدون تغییر (فقط ارسال ۳ بسته تست شبکه)."
		p.Steps = []ExecutionStep{{
			Kind: "command", Bin: "ping", Args: []string{"-c", "3", "-W", "2", host}, RequiresRoot: false,
			DisplayCmd: fmt.Sprintf("ping -c 3 -W 2 %s", host),
		}}

	case "sys.hardware.info":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (reads /proc and filesystem stats)."
		p.ChangesFA = "بدون تغییر (خواندن اطلاعات از /proc)."
		p.Steps = []ExecutionStep{{Kind: "builtin", BuiltinName: "hardware_info", DisplayCmd: "rs builtin sys.hardware.info"}}

	case "sys.os.info":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (reads /etc/os-release and runtime info)."
		p.ChangesFA = "بدون تغییر (خواندن مشخصات سیستم‌عامل)."
		p.Steps = []ExecutionStep{{Kind: "builtin", BuiltinName: "os_info", DisplayCmd: "rs builtin sys.os.info"}}

	case "sys.logs.errors":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (reads latest error logs from journalctl, secrets redacted)."
		p.ChangesFA = "بدون تغییر (خواندن خطاهای اخیر سیستم از journalctl)."
		p.Steps = []ExecutionStep{{
			Kind: "command", Bin: "journalctl", Args: []string{"-p", "3", "-n", "30", "--no-pager"}, RequiresRoot: false,
			DisplayCmd: "journalctl -p 3 -n 30 --no-pager",
		}}

	case "sys.power.info":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (reads /sys/class/power_supply and /sys/class/thermal)."
		p.ChangesFA = "بدون تغییر (خواندن وضعیت باتری و دما از /sys/class)."
		p.Steps = []ExecutionStep{{Kind: "builtin", BuiltinName: "power_info", DisplayCmd: "rs builtin sys.power.info"}}

	case "service.list":
		bin, args, _, ok := sysCtx.Profile.ResolveCommand("service_list", map[string]string{})
		if !ok {
			bin, args = "systemctl", []string{"list-units", "--type=service", "--state=failed", "--no-pager"}
		}
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (lists failed systemd services)."
		p.ChangesFA = "بدون تغییر (نمایش سرویس‌های دارای خطا)."
		p.Steps = []ExecutionStep{{
			Kind: "command", Bin: bin, Args: args, RequiresRoot: false,
			DisplayCmd: formatCmd(bin, args, false),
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
		p.ChangesEN = "None (offline KB matching + local LLM reasoning)."
		p.ChangesFA = "بدون تغییر (تطبیق با پایگاه دانش آفلاین + تحلیل مدل محلی)."
		p.ConsequencesEN = "Safe read-only analysis; secrets redacted before analysis."
		p.ConsequencesFA = "تحلیل امن؛ اطلاعات محرمانه پیش از بررسی پنهان می‌شوند."
		p.Steps = []ExecutionStep{{Kind: "builtin", BuiltinName: "error_analyze", DisplayCmd: "rs builtin log.error.analyze"}}

	case "sys.security.audit":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (reads /proc/sys, /proc/net/tcp, file modes, and RS audit chain)."
		p.ChangesFA = "بدون تغییر (ممیزی تنظیمات کرنل، مجوزها، پورت‌های عمومی و زنجیره ممیزی RS)."
		p.Steps = []ExecutionStep{{Kind: "builtin", BuiltinName: "security_audit", DisplayCmd: "rs builtin sys.security.audit"}}

	case "sys.startup.info":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (lists enabled systemd boot services)."
		p.ChangesFA = "بدون تغییر (نمایش سرویس‌های فعال در استارتاپ سیستم)."
		p.Steps = []ExecutionStep{{
			Kind: "command", Bin: "systemctl", Args: []string{"list-unit-files", "--type=service", "--state=enabled", "--no-pager"}, RequiresRoot: false,
			DisplayCmd: "systemctl list-unit-files --type=service --state=enabled --no-pager",
		}}

	case "net.dns.check":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (reads /etc/resolv.conf and /etc/hosts)."
		p.ChangesFA = "بدون تغییر (خواندن تنظیمات DNS از /etc/resolv.conf)."
		p.Steps = []ExecutionStep{{Kind: "builtin", BuiltinName: "dns_check", DisplayCmd: "rs builtin net.dns.check"}}

	case "net.connections":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (lists active TCP/UDP connections)."
		p.ChangesFA = "بدون تغییر (نمایش اتصالات فعال شبکه)."
		p.Steps = []ExecutionStep{{
			Kind: "command", Bin: "ss", Args: []string{"-tun"}, RequiresRoot: false,
			DisplayCmd: "ss -tun",
		}}

	case "storage.largest":
		rawRoot := expandHome(p.Params["root"], sysCtx.HomeDir)
		rawRoot = resolveSafeDefaultRoot(cfg, sysCtx, guard, rawRoot)
		if _, _, err := guard.ValidatePath(rawRoot, false); err != nil {
			return hardBlock(p, err.Error(), "مسیر اسکن خارج از مسیرهای مجاز RS است.")
		}
		p.Params["resolved_root"] = rawRoot
		p.AffectedPaths = []string{rawRoot}
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = fmt.Sprintf("None (scans %s without shell or symlink traversal).", rawRoot)
		p.ChangesFA = fmt.Sprintf("بدون تغییر (اسکن ایمن %s بدون shell و بدون دنبال‌کردن symlink).", rawRoot)
		p.Steps = []ExecutionStep{{Kind: "builtin", BuiltinName: "storage_largest", DisplayCmd: "rs builtin storage.largest " + rawRoot}}

	case "pkg.cache.info":
		p.RiskLevel = security.RiskReadOnly
		p.ChangesEN = "None (measures package manager cache sizes on disk)."
		p.ChangesFA = "بدون تغییر (اندازه‌گیری حجم کش مدیر بسته)."
		p.Steps = []ExecutionStep{{Kind: "builtin", BuiltinName: "pkg_cache_info", DisplayCmd: "rs builtin pkg.cache.info"}}
	}

	// Paranoid profile requires explicit confirmation even for read-only OS actions (not pure AI chat).
	if cfg.Security.Profile == config.ProfileParanoid && !p.HardBlocked && p.ActionID != "ai.chat" {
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

func resolveSafeDefaultRoot(cfg *config.Config, sysCtx osadapter.SystemContext, guard *security.PathGuard, candidate string) string {
	if candidate != "" {
		return candidate
	}
	if _, _, err := guard.ValidatePath(sysCtx.HomeDir, false); err == nil {
		return sysCtx.HomeDir
	}
	if len(cfg.Security.AllowedRoots) > 0 {
		return cfg.Security.AllowedRoots[0]
	}
	return sysCtx.HomeDir
}

func expandHome(p, home string) string {
	p = strings.TrimSpace(p)
	if p == "~" {
		return home
	}
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(home, p[2:])
	}
	return p
}

func (p *Plan) finalizeHash() {
	hashInput := struct {
		PlanID         string             `json:"plan_id"`
		ActionID       string             `json:"action_id"`
		RiskLevel      security.RiskLevel `json:"risk_level"`
		Params         map[string]string  `json:"params"`
		Steps          []ExecutionStep    `json:"steps"`
		RequiresPriv   bool               `json:"requires_privilege"`
		RequiresPhrase bool               `json:"requires_phrase"`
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
