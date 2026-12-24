package nlp

import (
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/rs-assistant/rs/internal/security"
)

// IntentResult is produced by either the deterministic fast-path or the local LLM.
type IntentResult struct {
	Language          string            `json:"language"` // "fa" | "en" | "mixed"
	NormalizedText    string            `json:"normalized_text"`
	ActionID          string            `json:"action_id"`
	Params            map[string]string `json:"params"`
	Confidence        float64           `json:"confidence"`
	Engine            string            `json:"engine"` // "fast_path" | "llm" | "none"
	NeedsLLM          bool              `json:"needs_llm"`
	Ambiguous         bool              `json:"ambiguous"`
	AmbiguityReasonFA string            `json:"ambiguity_reason_fa,omitempty"`
	AmbiguityReasonEN string            `json:"ambiguity_reason_en,omitempty"`
	ExplanationEN     string            `json:"explanation_en,omitempty"`
	ExplanationFA     string            `json:"explanation_fa,omitempty"`
}

var (
	// Common Persian/English software name aliases → canonical Arch/Debian package names.
	pkgAliases = map[string]string{
		"فایرفاکس":   "firefox",
		"firefox":    "firefox",
		"کرومیوم":    "chromium",
		"chromium":   "chromium",
		"کروم":       "chromium",
		"گیت":        "git",
		"git":        "git",
		"ویم":        "vim",
		"vim":        "vim",
		"نئوویم":     "neovim",
		"neovim":     "neovim",
		"nvim":       "neovim",
		"وی‌ال‌سی":   "vlc",
		"وی ال سی":   "vlc",
		"vlc":        "vlc",
		"کد":         "code",
		"vscode":     "code",
		"htop":       "htop",
		"btop":       "btop",
		"curl":       "curl",
		"wget":       "wget",
		"tmux":       "tmux",
		"python":     "python",
		"پایتون":     "python",
		"docker":     "docker",
		"داکر":       "docker",
		"gimp":       "gimp",
		"گیمپ":       "gimp",
		"libreoffice": "libreoffice",
		"لیبرآفیس":   "libreoffice",
		"obs":        "obs-studio",
		"telegram":   "telegram-desktop",
		"تلگرام":     "telegram-desktop",
		"kitty":      "kitty",
		"alacritty":  "alacritty",
		"fastfetch":  "fastfetch",
		"neofetch":   "neofetch",
		"unzip":      "unzip",
		"ripgrep":    "ripgrep",
		"rg":         "ripgrep",
		"jq":         "jq",
		"zsh":        "zsh",
		"node":       "nodejs",
		"nodejs":     "nodejs",
	}

	reMultiSpace = regexp.MustCompile(`\s+`)
	reHWShort    = regexp.MustCompile(`(?i)\b(cpu|ram|specs|memory)\b`)

	// File find extraction patterns.
	reQuoteFile     = regexp.MustCompile(`["'«»]([^"'«»/\n]{1,120})["'«»]`)
	reFileWithExt   = regexp.MustCompile(`(?i)\b([a-z0-9\p{L}_*-]+(?:\.[a-z0-9]{1,10})+)\b`)
	reDriveHintEN   = regexp.MustCompile(`(?i)\b(?:drive|disk|partition)\s+([a-z])\b|\b([a-z]):\\?`)
	reDriveHintFA   = regexp.MustCompile(`(?:درایو|پارتیشن|دیسک)\s*([a-zA-Z])\b`)
	rePathInQuery   = regexp.MustCompile(`(?:^|\s)(/(?:home|tmp|mnt|media|var|opt)[a-zA-Z0-9_./-]*)`)

	// Package extraction patterns.
	rePkgENInstall = regexp.MustCompile(`(?i)\b(?:install|add|setup|get)\s+(?:the\s+)?(?:package|app|software|program)?\s*([a-zA-Z0-9@._+-]+)\b`)
	rePkgENRemove  = regexp.MustCompile(`(?i)\b(?:remove|uninstall|delete|purge)\s+(?:the\s+)?(?:package|app|software|program)?\s*([a-zA-Z0-9@._+-]+)\b`)
	rePkgFAExtract = regexp.MustCompile(`(?:نصب|حذف|پاک|آن‌اینستال|ان اینستال)\s+(?:کن|کردن|بسته|پکیج|نرم‌افزار|برنامه)?\s*([a-zA-Z0-9@._+-]+)?`)
	rePkgFABefore  = regexp.MustCompile(`(?:بسته|پکیج|نرم‌افزار|نرم افزار|برنامه)?\s*([\p{L}a-zA-Z0-9@._+-]+)\s+(?:را|رو)?\s*(?:نصب|حذف|پاک|آن‌اینستال)`)

	// Service extraction.
	reSvcEN = regexp.MustCompile(`(?i)\b(?:service|unit|daemon|systemctl)\s+(?:status\s+|restart\s+)?([a-zA-Z0-9@._:-]+)\b`)
	reSvcENRev = regexp.MustCompile(`(?i)\b(?:status|check|restart|reload)\s+(?:the\s+)?([a-zA-Z0-9@._:-]+)\s+(?:service|unit|daemon)\b`)
	reSvcFA = regexp.MustCompile(`(?:سرویس|دیمون)\s+([a-zA-Z0-9@._:-]+)`)

	// Error analysis triggers.
	reErrorCue = regexp.MustCompile(`(?i)(error:|traceback|fatal:|segmentation fault|failed to|permission denied|command not found|no space left|could not get lock|unable to lock|cannot open shared object|invalid or corrupted package|out of memory|oom-killer|خطای?\s*ترمینال|این\s*خطا|تحلیل\s*خطا|علت\s*خطا|ارور)`)

	// Stop words that are never valid package names.
	pkgStopWords = map[string]bool{
		"it": true, "this": true, "that": true, "something": true, "anything": true, "app": true,
		"package": true, "software": true, "program": true, "please": true, "now": true, "me": true,
		"the": true, "a": true, "an": true, "all": true, "unused": true, "orphan": true,
		"این": true, "آن": true, "یه": true, "چیزی": true, "یک": true, "برنامه": true, "بسته": true,
		"پکیج": true, "نرم": true, "افزار": true, "نرم‌افزار": true, "لطفاً": true, "لطفا": true,
		"را": true, "رو": true, "کن": true, "می‌خوام": true, "برام": true,
		"غیرضروری": true, "یتیم": true, "اضافی": true, "فایل": true, "file": true, "my": true,
		"disk": true, "space": true, "wifi": true, "system": true, "service": true,
		"دیسک": true, "فضای": true, "وای‌فای": true, "سیستم": true, "سرویس": true,
	}
)

// Normalize converts Arabic Yeh/Kaf, Persian/Arabic digits, trims excess whitespace, and preserves ZWNJ.
func Normalize(input string) string {
	s := security.StripDangerousControlChars(input)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '\u064A', '\u0649': // Arabic Yeh / Alef Maksura → Persian Yeh
			b.WriteRune('\u06CC')
		case '\u0643': // Arabic Kaf → Persian Kaf
			b.WriteRune('\u06A9')
		case '\u06F0', '\u0660':
			b.WriteRune('0')
		case '\u06F1', '\u0661':
			b.WriteRune('1')
		case '\u06F2', '\u0662':
			b.WriteRune('2')
		case '\u06F3', '\u0663':
			b.WriteRune('3')
		case '\u06F4', '\u0664':
			b.WriteRune('4')
		case '\u06F5', '\u0665':
			b.WriteRune('5')
		case '\u06F6', '\u0666':
			b.WriteRune('6')
		case '\u06F7', '\u0667':
			b.WriteRune('7')
		case '\u06F8', '\u0668':
			b.WriteRune('8')
		case '\u06F9', '\u0669':
			b.WriteRune('9')
		default:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(reMultiSpace.ReplaceAllString(b.String(), " "))
}

// DetectLanguage identifies whether input is Persian, English, or mixed.
func DetectLanguage(text string) string {
	faCount, enCount := 0, 0
	for _, r := range text {
		if unicode.In(r, unicode.Arabic) {
			faCount++
		} else if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			enCount++
		}
	}
	if faCount == 0 && enCount > 0 {
		return "en"
	}
	if faCount > 0 && enCount == 0 {
		return "fa"
	}
	if faCount >= enCount {
		return "fa"
	}
	return "mixed"
}

// Classify executes the deterministic zero-LLM fast path.
func Classify(rawInput string) IntentResult {
	norm := Normalize(rawInput)
	lower := strings.ToLower(norm)
	// Collapse ZWNJ and spaces for Persian compound-word matching (e.g. "نرم‌افزار" == "نرم افزار").
	flat := strings.ReplaceAll(strings.ReplaceAll(lower, "\u200c", ""), " ", "")
	lang := DetectLanguage(norm)

	res := IntentResult{
		Language:       lang,
		NormalizedText: norm,
		Params:         map[string]string{},
		Engine:         "fast_path",
	}

	if norm == "" {
		res.Ambiguous = true
		res.NeedsLLM = false
		res.Engine = "none"
		res.AmbiguityReasonEN = "Empty request. Please describe what you want RS to do."
		res.AmbiguityReasonFA = "درخواست خالی است. لطفاً کار مورد نظر خود را بنویسید."
		return res
	}

	// 1. Terminal error analysis (high priority when error text/cues exist).
	if reErrorCue.MatchString(lower) || containsAny(flat, "تحلیلخطا", "خطایترمینال", "analyzethiserror", "explainerror", "whatdoesthiserrormean") {
		res.ActionID = "log.error.analyze"
		res.Params["error_text"] = norm
		res.Confidence = 0.90
		// Complex multi-line logs benefit from optional LLM enrichment after KB match.
		if len(norm) > 180 || strings.Count(norm, "\n") >= 2 {
			res.NeedsLLM = true
		}
		return res
	}

	// 2. Unused / orphan package detection (must precede pkg.remove to avoid false match!).
	if containsAny(flat,
		"نرمافزارهایغیرضروری", "نرمافزارهاییتیم", "بستههایغیرضروری", "بستههاییتیم",
		"پکیجهایغیرضروری", "پکیجهاییتیم", "برنامههایغیرضروری", "برنامههاییتیم",
		"پکیجیتیم", "بستهیتیم", "غیرضروری", "اضافی", "orphan", "unusedpackage",
		"unneededpackage", "bloatware", "unusedsoftware", "packagesnotneeded") {
		res.ActionID = "pkg.unused.detect"
		res.Confidence = 0.92
		return res
	}

	// 3. Wi-Fi / Network diagnostics.
	if containsAny(flat,
		"وایفا", "وایفای", "wi-fi", "wifi", "wlan", "wireless",
		"مشکلاتاتصال", "اینترنتقطع", "مشکلشبکه", "عیبیابیشبکه",
		"networkproblem", "networkissue", "networkdiagnostic", "diagnosenetwork",
		"diagnosewifi", "internetnotworking", "cannotconnect", "dnsissue", "networkdiagnostics") {
		res.ActionID = "net.wifi.diagnose"
		res.Confidence = 0.93
		return res
	}

	// 4. Disk usage inspection.
	if containsAny(flat,
		"فضایاشغال", "فضایخالی", "فضایآزاد", "حجممصرفی", "فضایدیسک", "دیسکپر",
		"diskusage", "diskspace", "freespace", "storageusage", "howmuchspace",
		"checkdisk", "df-h", "diskfull", "freediskspace", "فضای") &&
		containsAny(flat, "دیسک", "disk", "space", "storage", "df-h", "حجممصرفی", "آزاد", "خالی", "اشغال") {
		res.ActionID = "disk.usage"
		if m := rePathInQuery.FindStringSubmatch(norm); len(m) > 1 {
			res.Params["path"] = m[1]
		}
		res.Confidence = 0.94
		return res
	}

	// 5. Hardware information.
	if containsAny(flat,
		"اطلاعاتسختافزار", "مشخصاتسختافزار", "سختافزارسیستم", "مشخصاتسیستم",
		"مشخصاتپردازنده", "میزانرم", "مقداررم", "حافظهرم",
		"hardwareinfo", "systemspecs", "systemhardware", "showhardware",
		"memoryinfo", "cpuinfo", "lscpu", "cpumodel", "ramusage") ||
		reHWShort.MatchString(lower) {
		res.ActionID = "sys.hardware.info"
		res.Confidence = 0.92
		return res
	}

	// 6. OS / Distribution / Environment info.
	if containsAny(flat,
		"توزیعلینوکس", "نسخهسیستمعامل", "اطلاعاتسیستمعامل", "مدلسیستمعامل",
		"osinfo", "linuxdistro", "whatdistro", "whichdistro", "osversion",
		"kernelversion", "systeminfo", "environmentinfo", "packagemanager") {
		res.ActionID = "sys.os.info"
		res.Confidence = 0.91
		return res
	}

	// 7. File search (handles Windows drive hint like "درایو D" / "drive D").
	if (containsAny(flat, "پیداکن", "جستجو", "دنبالفایل", "فایلراپیدا") ||
		containsAny(lower, "find ", "search for", "locate ", "where is")) &&
		!containsAny(flat, "سرویس", "service") {
		res.ActionID = "file.find"
		if m := reQuoteFile.FindStringSubmatch(norm); len(m) > 1 {
			res.Params["pattern"] = m[1]
		} else if m := reFileWithExt.FindStringSubmatch(norm); len(m) > 1 {
			res.Params["pattern"] = m[1]
		}
		if m := reDriveHintFA.FindStringSubmatch(norm); len(m) > 1 {
			res.Params["drive_hint"] = strings.ToUpper(m[1])
		} else if m := reDriveHintEN.FindStringSubmatch(norm); len(m) > 1 {
			if m[1] != "" {
				res.Params["drive_hint"] = strings.ToUpper(m[1])
			} else if m[2] != "" {
				res.Params["drive_hint"] = strings.ToUpper(m[2])
			}
		}
		if m := rePathInQuery.FindStringSubmatch(norm); len(m) > 1 {
			res.Params["search_root"] = m[1]
		}
		if res.Params["pattern"] == "" {
			res.Ambiguous = true
			res.NeedsLLM = true
			res.Confidence = 0.45
			res.AmbiguityReasonEN = "Which filename or pattern should I search for?"
			res.AmbiguityReasonFA = "نام فایل یا الگوی جستجو مشخص نشده است. کدام فایل را پیدا کنم؟"
			return res
		}
		res.Confidence = 0.91
		return res
	}

	// 8. Package installation (EN + FA).
	if containsAny(flat, "نصبکن", "نصبکردن", "نصببشه", "نصب") ||
		strings.HasPrefix(lower, "install ") ||
		containsAny(lower, "install the ", "install package", "please install", "can you install", "could you please install", "setup package") {
		pkg := extractPackage(norm, flat, true)
		res.ActionID = "pkg.install"
		if pkg == "" {
			res.Ambiguous = true
			res.NeedsLLM = true
			res.Confidence = 0.42
			res.AmbiguityReasonEN = "Which package name would you like to install?"
			res.AmbiguityReasonFA = "نام نرم‌افزار یا بسته مورد نظر برای نصب مشخص نیست. چه بسته‌ای نصب شود؟"
			return res
		}
		res.Params["package"] = pkg
		res.Confidence = 0.93
		return res
	}

	// 9. Package removal (EN + FA) — distinct from file deletion.
	if containsAny(flat, "حذفبسته", "حذفپکیج", "حذفنرمافزار", "حذفبرنامه", "آنینستال", "انینستال", "پاککردنبسته", "پاککردنبرنامه") ||
		containsAny(lower, "uninstall ", "remove package", "purge package", "remove the package") ||
		(strings.HasPrefix(lower, "remove ") && !containsAny(lower, "file ", "folder ", "directory ", "/")) {
		pkg := extractPackage(norm, flat, false)
		res.ActionID = "pkg.remove"
		if pkg == "" {
			res.Ambiguous = true
			res.NeedsLLM = true
			res.Confidence = 0.40
			res.AmbiguityReasonEN = "Which package would you like to remove?"
			res.AmbiguityReasonFA = "نام بسته مورد نظر برای حذف مشخص نیست."
			return res
		}
		res.Params["package"] = pkg
		res.Confidence = 0.91
		return res
	}

	// 10. Service status / restart.
	if containsAny(flat, "سرویس", "service", "daemon", "systemctl", "unit") {
		svc := extractService(norm)
		if containsAny(flat, "ریستارت", "راهاندازیمجدد", "restart", "reload") {
			res.ActionID = "service.restart"
		} else {
			res.ActionID = "service.status"
		}
		if svc == "" {
			res.Ambiguous = true
			res.NeedsLLM = true
			res.Confidence = 0.45
			res.AmbiguityReasonEN = "Which systemd service name should I inspect or restart?"
			res.AmbiguityReasonFA = "نام سرویس systemd مورد نظر مشخص نشده است."
			return res
		}
		res.Params["service"] = svc
		res.Confidence = 0.89
		return res
	}

	// Fallback: low confidence → defer to lazy local LLM!
	res.Engine = "none"
	res.Confidence = 0.25
	res.NeedsLLM = true
	res.Ambiguous = true
	res.AmbiguityReasonEN = "Request could not be matched confidently by the fast-path; local LLM analysis recommended."
	res.AmbiguityReasonFA = "درخواست با مسیر سریع با اطمینان کافی تطبیق نیافت؛ بررسی با مدل محلی پیشنهاد می‌شود."
	return res
}

func extractPackage(norm, flat string, isInstall bool) string {
	lower := strings.ToLower(norm)
	// Match longest alias first so "neovim" deterministically beats "vim" (never rely on Go map order!).
	keys := make([]string, 0, len(pkgAliases))
	for alias := range pkgAliases {
		keys = append(keys, alias)
	}
	sort.Slice(keys, func(i, j int) bool {
		li, lj := len([]rune(keys[i])), len([]rune(keys[j]))
		if li != lj {
			return li > lj
		}
		return keys[i] < keys[j]
	})
	for _, alias := range keys {
		canonical := pkgAliases[alias]
		aliasFlat := strings.ReplaceAll(strings.ToLower(alias), "\u200c", "")
		if len([]rune(aliasFlat)) <= 2 {
			// Require word boundary for very short aliases (e.g., "rg").
			re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(alias) + `\b`)
			if re.MatchString(norm) {
				return canonical
			}
			continue
		}
		if strings.Contains(flat, aliasFlat) || strings.Contains(lower, strings.ToLower(alias)) {
			return canonical
		}
	}

	var candidates []string
	if isInstall {
		if m := rePkgENInstall.FindStringSubmatch(norm); len(m) > 1 {
			candidates = append(candidates, m[1])
		}
	} else {
		if m := rePkgENRemove.FindStringSubmatch(norm); len(m) > 1 {
			candidates = append(candidates, m[1])
		}
	}
	if m := rePkgFAExtract.FindStringSubmatch(norm); len(m) > 1 && m[1] != "" {
		candidates = append(candidates, m[1])
	}
	if m := rePkgFABefore.FindStringSubmatch(norm); len(m) > 1 && m[1] != "" {
		candidates = append(candidates, m[1])
	}

	for _, c := range candidates {
		cl := strings.ToLower(strings.TrimSpace(c))
		if cl == "" || pkgStopWords[cl] || pkgStopWords[strings.ReplaceAll(cl, "\u200c", "")] {
			continue
		}
		if security.ValidatePackageName(cl) == nil {
			return cl
		}
	}
	return ""
}

func extractService(norm string) string {
	for _, re := range []*regexp.Regexp{reSvcENRev, reSvcEN, reSvcFA} {
		if m := re.FindStringSubmatch(norm); len(m) > 1 {
			cand := strings.TrimSpace(m[1])
			cl := strings.ToLower(cand)
			if cl == "status" || cl == "restart" || cl == "check" || cl == "the" || cl == "را" || cl == "رو" {
				continue
			}
			if security.ValidateServiceName(cand) == nil {
				return cand
			}
		}
	}
	return ""
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
