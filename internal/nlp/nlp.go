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

	sortedPkgAliases = func() []string {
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
		return keys
	}()

	reMultiSpace  = regexp.MustCompile(`\s+`)
	reHWShort     = regexp.MustCompile(`(?i)\b(cpu|ram|specs|memory)\b`)
	reQuoteFile   = regexp.MustCompile(`["'«»]([^"'«»/\n]{1,120})["'«»]`)
	reFileWithExt = regexp.MustCompile(`(?i)\b([a-z0-9\p{L}_*-]+(?:\.[a-z0-9]{1,10})+)\b`)
	reDriveHintEN = regexp.MustCompile(`(?i)\b(?:drive|disk|partition)\s+([a-z])\b|\b([a-z]):\\?`)
	reDriveHintFA = regexp.MustCompile(`(?:درایو|پارتیشن|دیسک)\s*([a-zA-Z])\b`)
	rePathInQuery = regexp.MustCompile(`(?:^|\s)((?:~|/)(?:[a-zA-Z0-9_./-]*))`)
	reHostExtract = regexp.MustCompile(`(?i)\b((?:\d{1,3}\.){3}\d{1,3}|[a-z0-9](?:[a-z0-9-]*[a-z0-9])?(?:\.[a-z]{2,})+)\b`)

	rePkgENInstall = regexp.MustCompile(`(?i)\b(?:install|add|setup|get)\s+(?:the\s+)?(?:package|app|software|program)?\s*([a-zA-Z0-9@._+-]+)\b`)
	rePkgENRemove  = regexp.MustCompile(`(?i)\b(?:remove|uninstall|delete|purge)\s+(?:the\s+)?(?:package|app|software|program)?\s*([a-zA-Z0-9@._+-]+)\b`)
	rePkgENSearch  = regexp.MustCompile(`(?i)\b(?:search|lookup|find)\s+(?:for\s+)?(?:the\s+)?(?:package|pkg|app)\s+([a-zA-Z0-9@._+-]+)\b`)
	rePkgENInfo    = regexp.MustCompile(`(?i)\b(?:info|details|about|describe)\s+(?:for\s+|of\s+|about\s+)?(?:the\s+)?(?:package|pkg)\s+([a-zA-Z0-9@._+-]+)\b`)
	rePkgFAExtract = regexp.MustCompile(`(?:نصب|حذف|پاک|آن‌اینستال|ان اینستال|جستجو|اطلاعات)\s+(?:کن|کردن|بسته|پکیج|نرم‌افزار|برنامه)?\s*([a-zA-Z0-9@._+-]+)?`)
	rePkgFABefore  = regexp.MustCompile(`(?:بسته|پکیج|نرم‌افزار|نرم افزار|برنامه)?\s*([\p{L}a-zA-Z0-9@._+-]+)\s+(?:را|رو)?\s*(?:نصب|حذف|پاک|آن‌اینستال|جستجو)`)

	reCreateFileEN = regexp.MustCompile(`(?i)\b(?:create|write|make)\s+(?:a\s+)?file\s+([^\s]+)\s+(?:with(?:\s+content|\s+text)?|:)\s*(.+)$`)
	reCreateFileFA = regexp.MustCompile(`(?:فایل)\s+([^\s]+)\s+(?:را|رو)?\s*(?:بساز|بنویس|ایجاد کن)\s*(?:با\s*(?:متن|محتوای)?|:)\s*(.+)$`)

	reSvcEN    = regexp.MustCompile(`(?i)\b(?:service|unit|daemon|systemctl)\s+(?:status\s+|restart\s+)?([a-zA-Z0-9@._:-]+)\b`)
	reSvcENRev = regexp.MustCompile(`(?i)\b(?:status|check|restart|reload)\s+(?:the\s+)?([a-zA-Z0-9@._:-]+)\s+(?:service|unit|daemon)\b`)
	reSvcFA    = regexp.MustCompile(`(?:سرویس|دیمون)\s+([a-zA-Z0-9@._:-]+)`)

	reErrorCue = regexp.MustCompile(`(?i)(error:|traceback|fatal:|segmentation fault|failed to|permission denied|command not found|no space left|could not get lock|unable to lock|cannot open shared object|invalid or corrupted package|out of memory|oom-killer|خطای?\s*ترمینال|این\s*خطا|تحلیل\s*خطا|علت\s*خطا|ارور)`)

	reHowToEN = regexp.MustCompile(`(?i)^\s*(how\s+(?:do|can|to)|what\s+(?:is|are)|why\s+(?:is|does|did|do)|explain|compare|tell\s+me\s+about|difference\s+between|when\s+should|can\s+you\s+explain|hi|hello|hey|who\s+are\s+you)\b`)
	reHowToFA = regexp.MustCompile(`(چطور|چگونه|تفاوت|چیست|به\s*چه\s*معنی|یعنی\s*چی|توضیح\s*بده|معرفی\s*کن|راهنمایی\s*کن|بگو\s*چرا|چرا\s|سلام|خوبی|کی\s*هستی|چیکار\s*می‌تونی|چه\s*کارهایی|چه\s*تفاوتی)`)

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
		case '\u064A', '\u0649':
			b.WriteRune('\u06CC')
		case '\u0643':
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

// Classify executes the deterministic zero-LLM fast path covering 25 real Linux actions + ai.chat routing.
func Classify(rawInput string) IntentResult {
	norm := Normalize(rawInput)
	lower := strings.ToLower(norm)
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

	// 0. Instant slash commands (power-user CLI & GUI shortcut parity).
	if strings.HasPrefix(lower, "/") && !strings.Contains(lower, "etc/") && !strings.Contains(lower, "home/") && !strings.Contains(lower, "tmp/") {
		tok := strings.Fields(lower)[0]
		slashMap := map[string]string{
			"/audit":       "sys.security.audit",
			"/security":    "sys.security.audit",
			"/procs":       "process.top",
			"/top":         "process.top",
			"/ports":       "net.ports",
			"/conn":        "net.connections",
			"/connections": "net.connections",
			"/dns":         "net.dns.check",
			"/wifi":        "net.wifi.diagnose",
			"/disk":        "disk.usage",
			"/largest":     "storage.largest",
			"/hw":          "sys.hardware.info",
			"/os":          "sys.os.info",
			"/power":       "sys.power.info",
			"/errors":      "sys.logs.errors",
			"/startup":     "sys.startup.info",
			"/services":    "service.list",
			"/updates":     "pkg.updates.check",
			"/unused":      "pkg.unused.detect",
			"/cache":       "pkg.cache.info",
		}
		if aid, ok := slashMap[tok]; ok {
			res.ActionID = aid
			res.Confidence = 0.99
			return res
		}
	}

	// 0b. Fast-path routes for v0.3.0 diagnostics.
	if containsAny(flat,
		"ممیزیامنیتی", "بررسیامنیت", "امتیازامنیتی", "امنیتسیستم",
		"securityaudit", "securityposture", "securityscore", "securitycheck", "hardeningaudit") {
		res.ActionID = "sys.security.audit"
		res.Confidence = 0.95
		return res
	}
	if containsAny(flat,
		"سرویسهایبوت", "استارتاپ", "زمانبوت", "startupunits", "enabledservices", "bootservices", "boottime") {
		res.ActionID = "sys.startup.info"
		res.Confidence = 0.93
		return res
	}
	if containsAny(flat, "تنظیماتdns", "بررسیdns", "resolv.conf", "checkdns", "dnscheck", "dnsstatus", "nameserver") {
		res.ActionID = "net.dns.check"
		res.Confidence = 0.93
		return res
	}
	if containsAny(flat, "اتصالاتفعال", "اتصالاتشبکه", "activeconnection", "openconnection", "networkconnection") {
		res.ActionID = "net.connections"
		res.Confidence = 0.93
		return res
	}
	if containsAny(flat, "بزرگترینفایل", "فایلهایپرحجم", "largestfile", "biggestfile", "spacehog", "heavyfile") {
		res.ActionID = "storage.largest"
		if m := rePathInQuery.FindStringSubmatch(norm); len(m) > 1 {
			res.Params["root"] = m[1]
		}
		res.Confidence = 0.94
		return res
	}
	if containsAny(flat, "کشپکیج", "کشبسته", "حجمکش", "packagecache", "pkgcache", "pacmancache", "aptcache") {
		res.ActionID = "pkg.cache.info"
		res.Confidence = 0.93
		return res
	}

	// 1. Natural file creation (must run before generic rules).
	if m := reCreateFileEN.FindStringSubmatch(norm); len(m) == 3 {
		res.ActionID = "file.backup_and_write"
		res.Params["path"] = m[1]
		res.Params["content"] = m[2]
		res.Confidence = 0.90
		return res
	}
	if m := reCreateFileFA.FindStringSubmatch(norm); len(m) == 3 {
		res.ActionID = "file.backup_and_write"
		res.Params["path"] = m[1]
		res.Params["content"] = m[2]
		res.Confidence = 0.90
		return res
	}

	// 2. Terminal error analysis (high priority when error cues appear).
	if reErrorCue.MatchString(lower) || containsAny(flat, "تحلیلخطا", "خطایترمینال", "analyzethiserror", "explainerror", "whatdoesthiserrormean") {
		res.ActionID = "log.error.analyze"
		res.Params["error_text"] = norm
		res.Confidence = 0.90
		// Always ask local LLM to enrich terminal error explanations when available.
		res.NeedsLLM = true
		return res
	}

	// 3. Conversational / how-to / conceptual / greeting queries → route directly to local LLM ai.chat!
	if reHowToEN.MatchString(lower) || reHowToFA.MatchString(norm) {
		res.ActionID = "ai.chat"
		res.Confidence = 0.85
		res.NeedsLLM = true
		return res
	}

	// 4. Unused / orphan package detection.
	if containsAny(flat,
		"نرمافزارهایغیرضروری", "نرمافزارهاییتیم", "بستههایغیرضروری", "بستههاییتیم",
		"پکیجهایغیرضروری", "پکیجهاییتیم", "برنامههایغیرضروری", "برنامههاییتیم",
		"پکیجیتیم", "بستهیتیم", "غیرضروری", "اضافی", "orphan", "unusedpackage",
		"unneededpackage", "bloatware", "unusedsoftware", "packagesnotneeded") {
		res.ActionID = "pkg.unused.detect"
		res.Confidence = 0.92
		return res
	}

	// 5. Check available package updates.
	if containsAny(flat, "آپدیتجدید", "به‌روزرسانی", "بروزرسانی", "اپدیت", "checkupdate", "availableupdate", "pendingupdate", "upgradable") {
		res.ActionID = "pkg.updates.check"
		res.Confidence = 0.91
		return res
	}

	// 6. Package search & info (distinct from pkg.install / file.find).
	if m := rePkgENSearch.FindStringSubmatch(norm); len(m) > 1 {
		res.ActionID = "pkg.search"
		res.Params["package"] = m[1]
		res.Confidence = 0.92
		return res
	}
	if m := rePkgENInfo.FindStringSubmatch(norm); len(m) > 1 {
		res.ActionID = "pkg.info"
		res.Params["package"] = m[1]
		res.Confidence = 0.92
		return res
	}
	if containsAny(flat, "پکیج", "بسته") && containsAny(flat, "جستجو", "سرچ", "بگرد") && !containsAny(flat, "فایل") {
		pkg := extractPackage(norm, flat, false)
		if pkg != "" {
			res.ActionID = "pkg.search"
			res.Params["package"] = pkg
			res.Confidence = 0.90
			return res
		}
	}
	if containsAny(flat, "اطلاعاتبسته", "اطلاعاتپکیج", "جزئیاتبسته", "جزئیاتپکیج") {
		pkg := extractPackage(norm, flat, false)
		if pkg != "" {
			res.ActionID = "pkg.info"
			res.Params["package"] = pkg
			res.Confidence = 0.90
			return res
		}
	}

	// 7. Top running processes (avoid hijacking "install htop" / "remove htop").
	if (containsAny(flat, "پروسس", "فرایندهایپرمصرف", "پرمصرف", "برنامههایفعال", "مصرفرمفرایند", "topprocess", "runningprocess", "usingmyram", "usingcpu", "psaux", "taskmanager") ||
		(strings.Contains(flat, "htop") && !containsAny(flat, "نصب", "حذف", "install", "remove", "uninstall", "search", "جستجو"))) {
		res.ActionID = "process.top"
		res.Confidence = 0.93
		return res
	}

	// 8. Battery & thermal sensors.
	if containsAny(flat, "باتری", "باطری", "شارژ", "دمای", "حسگردما", "داغشده", "battery", "temperature", "thermal", "overheat", "cpuloadtemp") {
		res.ActionID = "sys.power.info"
		res.Confidence = 0.92
		return res
	}

	// 9. Recent system error logs.
	if containsAny(flat, "لاگخطا", "لاگهایخطا", "گزارشخطا", "لاگسیستم", "journalctl", "systemlog", "errorlog", "booterror", "recentlog") {
		res.ActionID = "sys.logs.errors"
		res.Confidence = 0.92
		return res
	}

	// 10. Open / listening ports.
	if containsAny(flat, "پورتهایباز", "پورتباز", "پورتها", "openport", "listeningport", "listeningsocket", "netstat") {
		res.ActionID = "net.ports"
		res.Confidence = 0.93
		return res
	}

	// 11. Bounded ping check.
	if containsAny(flat, "پینگ", "ping ") || strings.HasPrefix(lower, "ping") {
		res.ActionID = "net.ping"
		if m := reHostExtract.FindStringSubmatch(norm); len(m) > 1 {
			res.Params["host"] = m[1]
		} else {
			res.Params["host"] = "1.1.1.1"
		}
		res.Confidence = 0.92
		return res
	}

	// 12. Wi-Fi / Network diagnostics.
	if containsAny(flat,
		"وایفا", "وایفای", "wi-fi", "wifi", "wlan", "wireless",
		"مشکلاتاتصال", "اینترنتقطع", "مشکلشبکه", "عیبیابیشبکه",
		"networkproblem", "networkissue", "networkdiagnostic", "diagnosenetwork",
		"diagnosewifi", "internetnotworking", "cannotconnect", "dnsissue", "networkdiagnostics") {
		res.ActionID = "net.wifi.diagnose"
		res.Confidence = 0.93
		return res
	}

	// 13. Disk usage inspection.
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

	// 14. Hardware information.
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

	// 15. OS / Distribution / Environment info.
	if containsAny(flat,
		"توزیعلینوکس", "نسخهسیستمعامل", "اطلاعاتسیستمعامل", "مدلسیستمعامل",
		"osinfo", "linuxdistro", "whatdistro", "whichdistro", "osversion",
		"kernelversion", "systeminfo", "environmentinfo", "packagemanager") {
		res.ActionID = "sys.os.info"
		res.Confidence = 0.91
		return res
	}

	// 16. Directory listing.
	if containsAny(flat, "محتوایپوشه", "فایلهایپوشه", "لیستپوشه", "listfiles", "listdir", "showfilesin") ||
		strings.HasPrefix(lower, "ls ") || lower == "ls" {
		res.ActionID = "dir.list"
		if m := rePathInQuery.FindStringSubmatch(norm); len(m) > 1 {
			res.Params["path"] = m[1]
		}
		res.Confidence = 0.90
		return res
	}

	// 17. Read a text file safely.
	if (containsAny(flat, "فایل", "file") && containsAny(flat, "بخوان", "بخون", "محتوای", "read ", "open ", "show ")) ||
		strings.HasPrefix(lower, "cat ") || strings.HasPrefix(lower, "read ") {
		res.ActionID = "file.read"
		if m := rePathInQuery.FindStringSubmatch(norm); len(m) > 1 {
			res.Params["path"] = m[1]
		} else if m := reQuoteFile.FindStringSubmatch(norm); len(m) > 1 {
			res.Params["path"] = m[1]
		} else if m := reFileWithExt.FindStringSubmatch(norm); len(m) > 1 {
			res.Params["path"] = m[1]
		}
		if res.Params["path"] != "" {
			res.Confidence = 0.90
			return res
		}
	}

	// 18. Delete a single user file (backed up + High-risk typed confirmation!).
	if containsAny(flat, "حذففایل", "پاککردنفایل", "deletefile", "removefile") {
		res.ActionID = "file.delete"
		if m := rePathInQuery.FindStringSubmatch(norm); len(m) > 1 {
			res.Params["path"] = m[1]
		} else if m := reQuoteFile.FindStringSubmatch(norm); len(m) > 1 {
			res.Params["path"] = m[1]
		} else if m := reFileWithExt.FindStringSubmatch(norm); len(m) > 1 {
			res.Params["path"] = m[1]
		}
		if res.Params["path"] == "" {
			res.Ambiguous = true
			res.NeedsLLM = true
			res.Confidence = 0.40
			res.AmbiguityReasonEN = "Which file path should I delete?"
			res.AmbiguityReasonFA = "نام یا مسیر فایل برای حذف مشخص نشده است."
			return res
		}
		res.Confidence = 0.91
		return res
	}

	// 19. File search (handles Windows drive hint like "درایو D" / "drive D").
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

	// 20. Package installation (EN + FA).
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

	// 21. Package removal (EN + FA).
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

	// 22. Failed services list vs specific service status/restart.
	if containsAny(flat, "سرویسهایخراب", "سرویسهایمتوقف", "failedservice", "failedunit") {
		res.ActionID = "service.list"
		res.Confidence = 0.92
		return res
	}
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

	// Fallback: low confidence → hand over to the REAL local LLM (which can route to an action OR answer via ai.chat)!
	res.Engine = "none"
	res.ActionID = "ai.chat"
	res.Confidence = 0.30
	res.NeedsLLM = true
	res.Ambiguous = true
	res.AmbiguityReasonEN = "Request needs local LLM understanding."
	res.AmbiguityReasonFA = "درخواست نیازمند درک هوش مصنوعی محلی است."
	return res
}

func extractPackage(norm, flat string, isInstall bool) string {
	lower := strings.ToLower(norm)
	for _, alias := range sortedPkgAliases {
		canonical := pkgAliases[alias]
		aliasFlat := strings.ReplaceAll(strings.ToLower(alias), "\u200c", "")
		if len([]rune(aliasFlat)) <= 2 {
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
