package osadapter

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// AuditFinding describes a single read-only security posture check.
type AuditFinding struct {
	ID       string `json:"id"`
	Category string `json:"category"` // kernel | network | auth | filesystem | rs
	Status   string `json:"status"`   // pass | warn | info
	TitleEN  string `json:"title_en"`
	TitleFA  string `json:"title_fa"`
	DetailEN string `json:"detail_en"`
	DetailFA string `json:"detail_fa"`
	Weight   int    `json:"weight"`
}

// SecurityPosture holds the complete local Linux security posture snapshot.
type SecurityPosture struct {
	Score    int            `json:"score"`
	Grade    string         `json:"grade"` // A | B | C | D
	Passed   int            `json:"passed"`
	Warnings int            `json:"warnings"`
	Infos    int            `json:"infos"`
	Findings []AuditFinding `json:"findings"`
}

// RunSecurityAudit performs real, shell-free, read-only local Linux security checks.
func RunSecurityAudit(rsConfigPath string, offlineOnly bool, auditChainOK bool, auditEntries int) SecurityPosture {
	var findings []AuditFinding
	add := func(f AuditFinding) { findings = append(findings, f) }

	// 1. RS offline-only & zero-telemetry invariant.
	add(AuditFinding{
		ID:       "rs.offline_telemetry",
		Category: "rs",
		Status:   boolToStatus(offlineOnly, "pass", "warn"),
		TitleEN:  "RS Offline Mode & Zero Telemetry",
		TitleFA:  "حالت آفلاین RS و عدم ارسال تله‌متری",
		DetailEN: fmt.Sprintf("offline_only=%v; telemetry is hard-coded OFF.", offlineOnly),
		DetailFA: fmt.Sprintf("offline_only=%v؛ تله‌متری به‌صورت غیرقابل تغییر خاموش است.", offlineOnly),
		Weight:   15,
	})

	// 2. RS audit hash chain integrity.
	add(AuditFinding{
		ID:       "rs.audit_chain",
		Category: "rs",
		Status:   boolToStatus(auditChainOK, "pass", "warn"),
		TitleEN:  "Tamper-Evident Audit Chain (SHA-256)",
		TitleFA:  "زنجیره ممیزی ضد دستکاری (SHA-256)",
		DetailEN: fmt.Sprintf("Verified %d hash-chained entries.", auditEntries),
		DetailFA: fmt.Sprintf("%d رکورد زنجیره‌شده با هش بررسی شد.", auditEntries),
		Weight:   15,
	})

	// 3. RS config file permissions (should be 0600 or stricter).
	if rsConfigPath != "" {
		if fi, err := os.Stat(rsConfigPath); err == nil {
			mode := fi.Mode().Perm()
			ok := mode&0o077 == 0
			add(AuditFinding{
				ID:       "fs.rs_config_perm",
				Category: "filesystem",
				Status:   boolToStatus(ok, "pass", "warn"),
				TitleEN:  "RS Configuration Permissions",
				TitleFA:  "مجوز دسترسی فایل تنظیمات RS",
				DetailEN: fmt.Sprintf("%s mode=%04o (recommended 0600).", filepath.Base(rsConfigPath), mode),
				DetailFA: fmt.Sprintf("مجوز %s برابر %04o است (پیشنهاد: 0600).", filepath.Base(rsConfigPath), mode),
				Weight:   10,
			})
		}
	}

	// 4. User ~/.ssh permissions (if directory exists).
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		sshDir := filepath.Join(home, ".ssh")
		if fi, err := os.Stat(sshDir); err == nil && fi.IsDir() {
			mode := fi.Mode().Perm()
			ok := mode&0o077 == 0
			add(AuditFinding{
				ID:       "fs.ssh_dir_perm",
				Category: "filesystem",
				Status:   boolToStatus(ok, "pass", "warn"),
				TitleEN:  "~/.ssh Directory Permissions",
				TitleFA:  "مجوز دسترسی پوشه ~/.ssh",
				DetailEN: fmt.Sprintf("mode=%04o (recommended 0700).", mode),
				DetailFA: fmt.Sprintf("مجوز پوشه %04o است (پیشنهاد: 0700).", mode),
				Weight:   10,
			})
		} else {
			add(AuditFinding{
				ID:       "fs.ssh_dir_perm",
				Category: "filesystem",
				Status:   "info",
				TitleEN:  "~/.ssh Directory",
				TitleFA:  "پوشه ~/.ssh",
				DetailEN: "No ~/.ssh directory found for current user.",
				DetailFA: "پوشه ~/.ssh برای کاربر فعلی وجود ندارد.",
				Weight:   0,
			})
		}
	}

	// 5. Kernel ASLR (randomize_va_space == 2).
	if v, ok := readProcInt("/proc/sys/kernel/randomize_va_space"); ok {
		add(AuditFinding{
			ID:       "kernel.aslr",
			Category: "kernel",
			Status:   boolToStatus(v == 2, "pass", "warn"),
			TitleEN:  "Kernel ASLR (Address Space Randomization)",
			TitleFA:  "تصادفی‌سازی حافظه کرنل (ASLR)",
			DetailEN: fmt.Sprintf("kernel.randomize_va_space = %d (2 = full randomization).", v),
			DetailFA: fmt.Sprintf("مقدار randomize_va_space برابر %d است (2 = حفاظت کامل).", v),
			Weight:   12,
		})
	}

	// 6. Kernel pointer restriction (kptr_restrict >= 1).
	if v, ok := readProcInt("/proc/sys/kernel/kptr_restrict"); ok {
		add(AuditFinding{
			ID:       "kernel.kptr_restrict",
			Category: "kernel",
			Status:   boolToStatus(v >= 1, "pass", "warn"),
			TitleEN:  "Kernel Pointer Exposure (kptr_restrict)",
			TitleFA:  "مخفی‌سازی آدرس‌های کرنل (kptr_restrict)",
			DetailEN: fmt.Sprintf("kernel.kptr_restrict = %d (recommended >= 1).", v),
			DetailFA: fmt.Sprintf("مقدار kptr_restrict برابر %d است (پیشنهاد: 1 یا 2).", v),
			Weight:   8,
		})
	}

	// 7. dmesg restriction (dmesg_restrict == 1).
	if v, ok := readProcInt("/proc/sys/kernel/dmesg_restrict"); ok {
		add(AuditFinding{
			ID:       "kernel.dmesg_restrict",
			Category: "kernel",
			Status:   boolToStatus(v == 1, "pass", "warn"),
			TitleEN:  "Kernel Log Access (dmesg_restrict)",
			TitleFA:  "محدودیت دسترسی به لاگ کرنل (dmesg_restrict)",
			DetailEN: fmt.Sprintf("kernel.dmesg_restrict = %d (recommended 1).", v),
			DetailFA: fmt.Sprintf("مقدار dmesg_restrict برابر %d است (پیشنهاد: 1).", v),
			Weight:   8,
		})
	}

	// 8. Reverse-path filtering (rp_filter >= 1).
	if v, ok := readProcInt("/proc/sys/net/ipv4/conf/all/rp_filter"); ok {
		add(AuditFinding{
			ID:       "net.rp_filter",
			Category: "network",
			Status:   boolToStatus(v >= 1, "pass", "info"),
			TitleEN:  "IPv4 Reverse-Path Filtering",
			TitleFA:  "فیلتر ضدجعل مسیر شبکه (rp_filter)",
			DetailEN: fmt.Sprintf("net.ipv4.conf.all.rp_filter = %d.", v),
			DetailFA: fmt.Sprintf("مقدار rp_filter برابر %d است.", v),
			Weight:   7,
		})
	}

	// 9. Publicly exposed TCP listening sockets from /proc/net/tcp (pure Go, no shell).
	pubPorts := countPublicTCPListeners("/proc/net/tcp")
	add(AuditFinding{
		ID:       "net.public_listeners",
		Category: "network",
		Status:   boolToStatus(len(pubPorts) <= 2, "pass", "warn"),
		TitleEN:  "Non-Loopback Listening TCP Ports",
		TitleFA:  "پورت‌های TCP باز روی تمام رابط‌های شبکه",
		DetailEN: formatPubPorts(pubPorts, false),
		DetailFA: formatPubPorts(pubPorts, true),
		Weight:   10,
	})

	// 10. SSH server config (readable only if system allows).
	if raw, err := os.ReadFile("/etc/ssh/sshd_config"); err == nil {
		rootLogin := findSSHDirective(string(raw), "PermitRootLogin")
		if rootLogin == "" {
			rootLogin = "default"
		}
		bad := strings.EqualFold(rootLogin, "yes")
		add(AuditFinding{
			ID:       "auth.sshd_root",
			Category: "auth",
			Status:   boolToStatus(!bad, "pass", "warn"),
			TitleEN:  "SSH PermitRootLogin Policy",
			TitleFA:  "سیاست ورود مستقیم root در SSH",
			DetailEN: fmt.Sprintf("PermitRootLogin = %s.", rootLogin),
			DetailFA: fmt.Sprintf("مقدار PermitRootLogin برابر %s است.", rootLogin),
			Weight:   5,
		})
	} else {
		add(AuditFinding{
			ID:       "auth.sshd_root",
			Category: "auth",
			Status:   "info",
			TitleEN:  "SSH Server Config",
			TitleFA:  "تنظیمات سرور SSH",
			DetailEN: "No readable /etc/ssh/sshd_config (not installed or restricted).",
			DetailFA: "فایل /etc/ssh/sshd_config موجود یا قابل خواندن نیست.",
			Weight:   0,
		})
	}

	// Calculate weighted score (only over applicable weighted checks).
	totalWeight := 0
	earnedWeight := 0
	passed, warnings, infos := 0, 0, 0
	for _, f := range findings {
		switch f.Status {
		case "pass":
			passed++
			totalWeight += f.Weight
			earnedWeight += f.Weight
		case "warn":
			warnings++
			totalWeight += f.Weight
		default:
			infos++
		}
	}
	score := 100
	if totalWeight > 0 {
		score = (earnedWeight * 100) / totalWeight
	}
	grade := "A"
	switch {
	case score >= 90:
		grade = "A"
	case score >= 75:
		grade = "B"
	case score >= 60:
		grade = "C"
	default:
		grade = "D"
	}

	return SecurityPosture{
		Score:    score,
		Grade:    grade,
		Passed:   passed,
		Warnings: warnings,
		Infos:    infos,
		Findings: findings,
	}
}

// Format renders a clean plain-text summary for CLI/action outputs.
func (p SecurityPosture) Format() string {
	var b strings.Builder
	fmt.Fprintf(&b, "=== RS Local Security Posture Audit ===\n")
	fmt.Fprintf(&b, "Score: %d / 100 (Grade %s) | pass=%d warn=%d info=%d\n\n", p.Score, p.Grade, p.Passed, p.Warnings, p.Infos)
	for _, f := range p.Findings {
		tag := "[INFO]"
		if f.Status == "pass" {
			tag = "[PASS]"
		} else if f.Status == "warn" {
			tag = "[WARN]"
		}
		fmt.Fprintf(&b, "%s %-36s %s\n", tag, f.TitleEN, f.DetailEN)
	}
	return b.String()
}

func boolToStatus(ok bool, good, bad string) string {
	if ok {
		return good
	}
	return bad
}

func readProcInt(path string) (int, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	v, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		return 0, false
	}
	return v, true
}

func countPublicTCPListeners(path string) []int {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	seen := map[int]bool{}
	var ports []int
	lines := strings.Split(string(raw), "\n")
	for i := 1; i < len(lines); i++ {
		fields := strings.Fields(lines[i])
		if len(fields) < 4 {
			continue
		}
		// State 0A = TCP_LISTEN
		if fields[3] != "0A" {
			continue
		}
		parts := strings.Split(fields[1], ":")
		if len(parts) != 2 {
			continue
		}
		ipHex := parts[0]
		// 0100007F is 127.0.0.1 in little-endian hex.
		if ipHex == "0100007F" || strings.HasSuffix(ipHex, "7F") {
			continue
		}
		portVal, err := strconv.ParseInt(parts[1], 16, 32)
		if err != nil || portVal <= 0 {
			continue
		}
		p := int(portVal)
		if !seen[p] {
			seen[p] = true
			ports = append(ports, p)
		}
	}
	return ports
}

func formatPubPorts(ports []int, fa bool) string {
	if len(ports) == 0 {
		if fa {
			return "هیچ پورت TCP عمومی (غیر loopback) باز نیست."
		}
		return "No non-loopback TCP ports listening (excellent)."
	}
	strs := make([]string, 0, min(len(ports), 8))
	for i := 0; i < len(ports) && i < 8; i++ {
		strs = append(strs, strconv.Itoa(ports[i]))
	}
	extra := ""
	if len(ports) > 8 {
		extra = fmt.Sprintf(" (+%d more)", len(ports)-8)
	}
	if fa {
		return fmt.Sprintf("%d پورت روی آدرس عمومی باز است: %s%s", len(ports), strings.Join(strs, ", "), extra)
	}
	return fmt.Sprintf("%d public listener(s) detected: %s%s", len(ports), strings.Join(strs, ", "), extra)
}

func findSSHDirective(content, key string) string {
	target := strings.ToLower(key)
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 && strings.ToLower(fields[0]) == target {
			return fields[1]
		}
	}
	return ""
}
