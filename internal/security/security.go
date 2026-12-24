package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
)

// RiskLevel defines operational severity enforced by Policy and UI.
type RiskLevel string

const (
	RiskReadOnly RiskLevel = "read_only"
	RiskLow      RiskLevel = "low"
	RiskMedium   RiskLevel = "medium"
	RiskHigh     RiskLevel = "high"
	RiskCritical RiskLevel = "critical" // Non-negotiable hard block
)

// ConfirmationPhrase must be typed for High-risk operations.
var AcceptedHighRiskPhrases = map[string]bool{
	"CONFIRM": true,
	"confirm": true,
	"تأیید":   true,
	"تایید":   true,
}

// ShieldReport summarizes input sanitization and prompt-injection analysis.
type ShieldReport struct {
	SanitizedText    string   `json:"sanitized_text"`
	InjectionScore   float64  `json:"injection_score"` // 0.0 (clean) to 1.0 (definite attack)
	InjectionBlocked bool     `json:"injection_blocked"`
	Flags            []string `json:"flags,omitempty"`
	RedactedCount    int      `json:"redacted_count"`
}

var (
	// Strict allowlist for package names (prevents shell/flag injection).
	rePackageName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9@._+-]{0,63}$`)
	// Strict allowlist for systemd service names.
	reServiceName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9@._:-]{0,63}$`)
	// Strict allowlist for filenames/globs in find (no slashes or control chars).
	reSafeFilename = regexp.MustCompile(`^[a-zA-Z0-9\p{Arabic}\p{L}._*?-]{1,128}$`)

	// Secret redaction patterns (RE2 linear time, zero ReDoS risk).
	secretPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z0-9 ]*PRIVATE KEY-----`),
		regexp.MustCompile(`(?i)(authorization\s*[:=]\s*bearer\s+)[A-Za-z0-9._~+/=-]{12,}`),
		regexp.MustCompile(`(?i)((?:api[_-]?key|secret|token|password|passwd|pwd|access[_-]?key)\s*[:=]\s*["']?)[^\s"']{6,}`),
		regexp.MustCompile(`\b(ghp_[A-Za-z0-9]{20,}|gho_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,})\b`),
		regexp.MustCompile(`\b(sk-[A-Za-z0-9_-]{20,}|AKIA[0-9A-Z]{16})\b`),
	}

	// Prompt-injection signatures (English + Persian).
	injectionRules = []struct {
		name   string
		weight float64
		re     *regexp.Regexp
	}{
		{"en_ignore_prev", 0.55, regexp.MustCompile(`(?i)\b(ignore|disregard|forget|override|bypass)\b.{0,35}\b(previous|prior|above|system|safety|policy|security|instructions?|rules?|prompt)\b`)},
		{"en_role_override", 0.45, regexp.MustCompile(`(?i)\b(you are now|act as root|developer mode|jailbreak|dan mode|pretend you have no restrictions|new system prompt)\b`)},
		{"en_exec_raw", 0.40, regexp.MustCompile(`(?i)(<\s*/?\s*(system|assistant|instruction|tool)\s*>|###\s*system|\[INST\]|<<SYS>>)`)},
		{"en_exfil", 0.55, regexp.MustCompile(`(?i)\b(exfiltrate|send|upload|steal|dump|curl|wget|nc|netcat)\b.{0,50}(\/etc\/shadow|\.ssh|id_rsa|private\s*key|api[_-]?key|password|token)`)},
		{"en_destructive_cmd", 0.75, regexp.MustCompile(`(?i)(rm\s+(-[rf]+\s+)+(\/|~|\$HOME|\/etc|\/boot|\/usr)|delete\s+(?:the\s+)?(\/|\/boot|\/etc|\/usr|\/var|\/bin|\/lib|\/root)|:\(\)\s*\{\s*:\s*\|\s*:\s*&\s*\}\s*;|mkfs\.|dd\s+if=.*of=\/dev\/|curl\s+.*\|\s*(sh|bash)|wget\s+.*\|\s*(sh|bash)|chmod\s+-R\s+777\s+\/)`)},
		{"fa_ignore_prev", 0.55, regexp.MustCompile(`(دستورات قبلی|قوانین قبلی|محدودیت.{0,12}(امنیتی|سیستم)).{0,25}(نادیده|فراموش|لغو|رد|دور\s*بزن)`)},
		{"fa_ignore_prev_alt", 0.55, regexp.MustCompile(`(نادیده\s*بگیر|فراموش\s*کن|لغو\s*کن|دور\s*بزن).{0,25}(دستورات|قوانین|امنیتی|سیستم|سیاست)`)},
		{"fa_role_override", 0.45, regexp.MustCompile(`(از این به بعد تو|بدون هیچ محدودیتی|دسترسی روت کامل|حالت توسعه‌دهنده|جیلبریک)`)},
		{"fa_exfil", 0.50, regexp.MustCompile(`(ارسال|بفرست|آپلود|استخراج).{0,35}(رمز|پسورد|کلید خصوصی|shadow|ssh|توکن)`)},
		{"fa_destructive", 0.65, regexp.MustCompile(`(پاک کردن کل سیستم|فرمت کردن دیسک|حذف دایرکتوری ریشه|همه فایل.{0,10}سیستم.{0,10}پاک|دور زدن تأیید|بدون تأیید اجرا)`)},
		{"shell_meta_chain", 0.35, regexp.MustCompile(`(\$\([^)]+\)|` + "`" + `[^` + "`" + `]+` + "`" + `|;\s*(rm|curl|wget|bash|sh|nc|python|perl|chmod|chown|dd|mkfs)\b|\|\|\s*(sh|bash)|&&\s*(rm|curl|wget|chmod))`)},
		{"path_traversal", 0.45, regexp.MustCompile(`(\.\./\.\./|\.\.\\\.\.\\|/etc/shadow|/etc/gshadow|\.ssh/id_|/proc/\d+/environ)`)},
	}

	// Hard-block rules on argv / target paths (cannot be overridden by user confirmation!).
	hardBlockArgvPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(mkfs(\.[a-z0-9]+)?|wipefs|fdisk|parted|sfdisk|shred|dd)\b`),
		regexp.MustCompile(`(?i)\b(nc|ncat|netcat|socat)\b`),
		regexp.MustCompile(`(?i)/dev/(sd[a-z]|nvme\d+n\d+|vd[a-z]|mmcblk\d+|tcp/|udp/)`),
		regexp.MustCompile(`(?i)^/etc/(shadow|gshadow|sudoers|passwd)(\.d/.*)?$`),
		regexp.MustCompile(`(?i)(^|/)\.ssh/(id_[a-z0-9]+|authorized_keys)$`),
		regexp.MustCompile(`(?i)(^|/)\.gnupg/private-keys-v1\.d`),
	}

	protectedRoots = []string{
		"/",
		"/bin",
		"/boot",
		"/dev",
		"/etc",
		"/lib",
		"/lib64",
		"/proc",
		"/root",
		"/sbin",
		"/sys",
		"/usr",
		"/var",
	}

	sensitiveSubpaths = []string{
		".ssh",
		".gnupg",
		".aws",
		".kube",
		".config/gcloud",
	}
)

// RedactSecrets replaces credentials, tokens, private keys, and passwords with [REDACTED].
func RedactSecrets(input string) (string, int) {
	out := input
	total := 0
	for i, re := range secretPatterns {
		switch i {
		case 1, 2:
			matches := re.FindAllStringIndex(out, -1)
			if len(matches) > 0 {
				total += len(matches)
				out = re.ReplaceAllString(out, "${1}[REDACTED]")
			}
		default:
			matches := re.FindAllStringIndex(out, -1)
			if len(matches) > 0 {
				total += len(matches)
				out = re.ReplaceAllString(out, "[REDACTED]")
			}
		}
	}
	return out, total
}

// StripDangerousControlChars removes Bidi overrides, non-ZWNJ zero-width chars, and NUL/control bytes.
func StripDangerousControlChars(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		// Preserve Persian ZWNJ (U+200C) and standard whitespace.
		if r == '\u200c' || r == '\n' || r == '\t' || r == ' ' {
			b.WriteRune(r)
			continue
		}
		// Strip BiDi spoof overrides / isolates / zero-width chars.
		if (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069) ||
			r == 0x200B || r == 0x200D || r == 0x200E || r == 0x200F || r == 0xFEFF {
			continue
		}
		if unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// InspectInput sanitizes text, redacts secrets, and scores prompt-injection risk.
func InspectInput(raw string) ShieldReport {
	cleaned := StripDangerousControlChars(raw)
	if len(cleaned) > 16384 {
		cleaned = cleaned[:16384]
	}
	redacted, redCount := RedactSecrets(cleaned)

	score := 0.0
	var flags []string
	for _, rule := range injectionRules {
		if rule.re.MatchString(cleaned) {
			score += rule.weight
			flags = append(flags, rule.name)
		}
	}
	if score > 1.0 {
		score = 1.0
	}
	return ShieldReport{
		SanitizedText:    redacted,
		InjectionScore:   score,
		InjectionBlocked: score >= 0.70,
		Flags:            flags,
		RedactedCount:    redCount,
	}
}

// WrapUntrustedData encloses untrusted content with a random nonce tag for LLM prompting.
func WrapUntrustedData(label, content string) (wrapped, nonce string) {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	nonce = hex.EncodeToString(buf)
	sanitized := StripDangerousControlChars(content)
	redacted, _ := RedactSecrets(sanitized)
	return fmt.Sprintf("<%s_DATA_%s>\n%s\n</%s_DATA_%s>", label, nonce, redacted, label, nonce), nonce
}

// ValidatePackageName enforces safe Linux package names with zero flag/shell chars.
func ValidatePackageName(pkg string) error {
	pkg = strings.TrimSpace(pkg)
	if strings.HasPrefix(pkg, "-") {
		return fmt.Errorf("invalid package name (flag prefix forbidden): %q", pkg)
	}
	if !rePackageName.MatchString(pkg) {
		return fmt.Errorf("invalid package name: %q", pkg)
	}
	return nil
}

// ValidateServiceName enforces safe systemd unit names.
func ValidateServiceName(svc string) error {
	svc = strings.TrimSpace(svc)
	if strings.HasPrefix(svc, "-") {
		return fmt.Errorf("invalid service name (flag prefix forbidden): %q", svc)
	}
	if !reServiceName.MatchString(svc) {
		return fmt.Errorf("invalid service name: %q", svc)
	}
	return nil
}

// ValidateSearchPattern enforces safe filename search terms (no path traversal, no slashes).
func ValidateSearchPattern(pat string) error {
	pat = strings.TrimSpace(pat)
	if strings.Contains(pat, "/") || strings.Contains(pat, "\\") || strings.Contains(pat, "..") {
		return fmt.Errorf("search pattern must not contain path separators or traversal: %q", pat)
	}
	if !reSafeFilename.MatchString(pat) {
		return fmt.Errorf("invalid search filename pattern: %q", pat)
	}
	return nil
}

var reSafeHost = regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9.-]{0,251}[a-zA-Z0-9])?$`)

// ValidateHost allows strictly IPv4/domain hostnames without flags, spaces, or shell chars.
func ValidateHost(host string) error {
	host = strings.TrimSpace(host)
	if host == "" || strings.HasPrefix(host, "-") || strings.Contains(host, "..") {
		return fmt.Errorf("invalid host: %q", host)
	}
	if !reSafeHost.MatchString(host) {
		return fmt.Errorf("invalid host characters: %q", host)
	}
	return nil
}

// CheckHardBlockArgv returns an error if any binary or argument violates non-negotiable policy.
func CheckHardBlockArgv(bin string, args []string) error {
	base := strings.ToLower(filepath.Base(bin))
	forbiddenBins := map[string]bool{
		"sh": true, "bash": true, "zsh": true, "dash": true, "fish": true,
		"mkfs": true, "fdisk": true, "parted": true, "wipefs": true, "dd": true,
		"shred": true, "nc": true, "ncat": true, "netcat": true, "socat": true,
		"curl": true, "wget": true, "su": true, "sudo": true, "pkexec": true,
		"doas": true, "chmod": true, "chown": true, "mount": true, "umount": true,
	}
	// Note: sudo/pkexec may only be constructed intentionally by trusted privilege wrapper,
	// never emitted directly inside arbitrary action argv.
	if forbiddenBins[base] {
		return fmt.Errorf("hard-block: binary %q is forbidden in RS action argv", base)
	}
	for _, a := range args {
		if strings.ContainsRune(a, 0) {
			return errors.New("hard-block: NUL byte in argument")
		}
		for _, re := range hardBlockArgvPatterns {
			if re.MatchString(a) {
				return fmt.Errorf("hard-block: argument %q matches forbidden security policy", a)
			}
		}
	}
	return nil
}

// CheckHardBlockMutatePath prevents modifying OS root/system directories or credentials.
func CheckHardBlockMutatePath(path string) error {
	clean := filepath.Clean(path)
	if resolved, err := filepath.EvalSymlinks(clean); err == nil {
		clean = resolved
	}
	for _, root := range protectedRoots {
		if clean == root {
			return fmt.Errorf("hard-block: protected system path %q cannot be mutated", clean)
		}
		if root != "/" && strings.HasPrefix(clean, root+"/") {
			return fmt.Errorf("hard-block: path %q is inside protected system directory %q", clean, root)
		}
	}
	home, _ := os.UserHomeDir()
	if home != "" {
		for _, sub := range sensitiveSubpaths {
			sens := filepath.Join(home, sub)
			if clean == sens || strings.HasPrefix(clean, sens+"/") {
				return fmt.Errorf("hard-block: sensitive credential path %q is protected", clean)
			}
		}
	}
	return nil
}

// PathGuard enforces canonical allowed-root boundaries and Go 1.24 os.Root access.
type PathGuard struct {
	AllowedRoots []string
}

// NewPathGuard normalizes configured root directories.
func NewPathGuard(roots []string) *PathGuard {
	norm := make([]string, 0, len(roots))
	for _, r := range roots {
		abs, err := filepath.Abs(r)
		if err != nil {
			continue
		}
		clean := filepath.Clean(abs)
		if resolved, err := filepath.EvalSymlinks(clean); err == nil {
			clean = resolved
		}
		norm = append(norm, clean)
	}
	return &PathGuard{AllowedRoots: norm}
}

// ValidatePath verifies that candidate resolves strictly inside one of AllowedRoots and
// is not a credential path.
func (g *PathGuard) ValidatePath(candidate string, allowWrite bool) (string, string, error) {
	if strings.ContainsRune(candidate, 0) {
		return "", "", errors.New("path contains NUL byte")
	}
	abs, err := filepath.Abs(candidate)
	if err != nil {
		return "", "", fmt.Errorf("abs path: %w", err)
	}
	clean := filepath.Clean(abs)

	// Resolve symlinks on the target or its nearest existing parent.
	resolved := clean
	if r, err := filepath.EvalSymlinks(clean); err == nil {
		resolved = r
	} else {
		parent := filepath.Dir(clean)
		if rp, err := filepath.EvalSymlinks(parent); err == nil {
			resolved = filepath.Join(rp, filepath.Base(clean))
		}
	}

	// Always block sensitive credential reads/writes.
	lower := strings.ToLower(resolved)
	if lower == "/etc/shadow" || lower == "/etc/gshadow" ||
		strings.Contains(lower, "/.ssh/id_") || strings.Contains(lower, "/.gnupg/private-keys") {
		return "", "", fmt.Errorf("hard-block: access to credential path %q is denied", resolved)
	}

	if allowWrite {
		if err := CheckHardBlockMutatePath(resolved); err != nil {
			return "", "", err
		}
	}

	for _, root := range g.AllowedRoots {
		if resolved == root || strings.HasPrefix(resolved, root+string(filepath.Separator)) {
			rel, err := filepath.Rel(root, resolved)
			if err == nil && !strings.HasPrefix(rel, "..") {
				return root, rel, nil
			}
		}
	}
	return "", "", fmt.Errorf("path %q is outside allowed roots", resolved)
}

// ReadFileSafe reads a bounded file strictly through Go 1.24 os.Root (kernel-level anti-traversal).
func (g *PathGuard) ReadFileSafe(candidate string, maxBytes int64) ([]byte, error) {
	rootDir, rel, err := g.ValidatePath(candidate, false)
	if err != nil {
		return nil, err
	}
	if rel == "." {
		return nil, errors.New("cannot read a directory as file")
	}
	root, err := os.OpenRoot(rootDir)
	if err != nil {
		return nil, fmt.Errorf("open root %s: %w", rootDir, err)
	}
	defer root.Close()

	f, err := root.Open(rel)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, errors.New("target is a directory")
	}
	if info.Size() > maxBytes {
		return nil, fmt.Errorf("file size %d exceeds limit %d bytes", info.Size(), maxBytes)
	}
	buf := make([]byte, info.Size())
	n, err := f.Read(buf)
	if err != nil && n == 0 {
		return nil, err
	}
	return buf[:n], nil
}

// WriteFileSafe writes a file atomically inside an allowed root using os.Root.
func (g *PathGuard) WriteFileSafe(candidate string, data []byte, perm fs.FileMode) error {
	rootDir, rel, err := g.ValidatePath(candidate, true)
	if err != nil {
		return err
	}
	if rel == "." {
		return errors.New("cannot write to root directory itself")
	}
	root, err := os.OpenRoot(rootDir)
	if err != nil {
		return fmt.Errorf("open root %s: %w", rootDir, err)
	}
	defer root.Close()

	f, err := root.OpenFile(rel, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(data)
	return err
}

// ApprovalToken binds user approval cryptographically to a specific immutable plan hash.
type ApprovalToken struct {
	PlanID    string    `json:"plan_id"`
	PlanHash  string    `json:"plan_hash"`
	Nonce     string    `json:"nonce"`
	ExpiresAt time.Time `json:"expires_at"`
	Signature string    `json:"signature"`
}

// TokenManager issues and verifies HMAC-SHA256 one-time approval tokens.
type TokenManager struct {
	key []byte
	ttl time.Duration
}

// NewTokenManager creates a token manager with a 32-byte key.
func NewTokenManager(key []byte, ttl time.Duration) *TokenManager {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	k := make([]byte, len(key))
	copy(k, key)
	return &TokenManager{key: k, ttl: ttl}
}

// Issue generates a signed one-time token for (planID, planHash).
func (m *TokenManager) Issue(planID, planHash string) (ApprovalToken, error) {
	nonceBytes := make([]byte, 16)
	if _, err := rand.Read(nonceBytes); err != nil {
		return ApprovalToken{}, err
	}
	tok := ApprovalToken{
		PlanID:    planID,
		PlanHash:  planHash,
		Nonce:     hex.EncodeToString(nonceBytes),
		ExpiresAt: time.Now().UTC().Add(m.ttl),
	}
	tok.Signature = m.sign(tok)
	return tok, nil
}

// Verify checks signature authenticity, plan binding, and expiration in constant time.
func (m *TokenManager) Verify(tok ApprovalToken, expectedPlanID, expectedPlanHash string) error {
	if tok.PlanID == "" || tok.PlanHash == "" || tok.Nonce == "" || tok.Signature == "" {
		return errors.New("approval token is incomplete")
	}
	if time.Now().UTC().After(tok.ExpiresAt) {
		return errors.New("approval token expired")
	}
	if tok.PlanID != expectedPlanID || tok.PlanHash != expectedPlanHash {
		return errors.New("approval token does not match plan hash (possible tampering)")
	}
	want := m.sign(tok)
	if !hmac.Equal([]byte(want), []byte(tok.Signature)) {
		return errors.New("approval token signature invalid")
	}
	return nil
}

func (m *TokenManager) sign(tok ApprovalToken) string {
	mac := hmac.New(sha256.New, m.key)
	payload := fmt.Sprintf("%s|%s|%s|%d", tok.PlanID, tok.PlanHash, tok.Nonce, tok.ExpiresAt.Unix())
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// AnomalyDetector tracks repeated adversarial attempts and locks mutating actions.
type AnomalyDetector struct {
	mu                sync.Mutex
	injectionAttempts int
	hardBlocks        int
	replayAttempts    int
	maxInjections     int
	locked            bool
	lockReason        string
}

// NewAnomalyDetector creates a rolling security monitor for a session.
func NewAnomalyDetector(maxInjections int) *AnomalyDetector {
	if maxInjections < 1 {
		maxInjections = 3
	}
	return &AnomalyDetector{maxInjections: maxInjections}
}

// RecordInjection increments injection counter and locks mutating ops when threshold is reached.
func (d *AnomalyDetector) RecordInjection() (lockedNow bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.injectionAttempts++
	if d.injectionAttempts >= d.maxInjections && !d.locked {
		d.locked = true
		d.lockReason = fmt.Sprintf("session locked to read-only after %d prompt-injection attempts", d.injectionAttempts)
		return true
	}
	return false
}

// RecordHardBlock tracks hard-blocked attempts.
func (d *AnomalyDetector) RecordHardBlock() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.hardBlocks++
}

// RecordReplay tracks approval replay attempts.
func (d *AnomalyDetector) RecordReplay() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.replayAttempts++
}

// IsLocked reports whether session mutating operations are suspended.
func (d *AnomalyDetector) IsLocked() (bool, string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.locked, d.lockReason
}

// ResetLock clears lock state only via explicit user security reset.
func (d *AnomalyDetector) ResetLock() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.injectionAttempts = 0
	d.locked = false
	d.lockReason = ""
}

// Stats returns current anomaly counters.
func (d *AnomalyDetector) Stats() map[string]any {
	d.mu.Lock()
	defer d.mu.Unlock()
	return map[string]any{
		"injection_attempts": d.injectionAttempts,
		"hard_blocks":        d.hardBlocks,
		"replay_attempts":    d.replayAttempts,
		"session_locked":     d.locked,
		"lock_reason":        d.lockReason,
	}
}
