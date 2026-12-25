package core

import (
	"fmt"
	"strings"
	"time"

	"github.com/rs-assistant/rs/internal/config"
	"github.com/rs-assistant/rs/internal/osadapter"
	"github.com/rs-assistant/rs/internal/planner"
	"github.com/rs-assistant/rs/internal/security"
)

// DiagnosticReport bundles a complete redacted system + security snapshot for export.
type DiagnosticReport struct {
	GeneratedAt   string                         `json:"generated_at"`
	RSVersion     string                         `json:"rs_version"`
	OfflineOnly   bool                           `json:"offline_only"`
	Telemetry     bool                           `json:"telemetry"`
	System        osadapter.SystemContext        `json:"system"`
	TopProcesses  []osadapter.ProcessInfo        `json:"top_processes"`
	PowerThermal  osadapter.PowerThermalSnapshot `json:"power_thermal"`
	SecurityAudit osadapter.SecurityPosture      `json:"security_audit"`
	AuditEntries  int                            `json:"audit_entries"`
	AuditChainOK  bool                           `json:"audit_chain_ok"`
	ActionsCount  int                            `json:"actions_count"`
}

// SecurityAudit runs a live, read-only local security posture audit incorporating RS audit chain state.
func (e *Engine) SecurityAudit() osadapter.SecurityPosture {
	cfg := e.Config()
	n, err := e.VerifyAudit()
	return osadapter.RunSecurityAudit(cfg.ConfigPath(), cfg.Security.OfflineOnly, err == nil, n)
}

// GenerateReport produces a complete redacted diagnostic report.
func (e *Engine) GenerateReport() DiagnosticReport {
	cfg := e.Config()
	sysCtx := e.SystemContext()
	n, err := e.VerifyAudit()
	auditOK := err == nil
	return DiagnosticReport{
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
		RSVersion:     config.Version,
		OfflineOnly:   cfg.Security.OfflineOnly,
		Telemetry:     false,
		System:        sysCtx,
		TopProcesses:  e.TopProcesses(12),
		PowerThermal:  e.PowerThermal(),
		SecurityAudit: osadapter.RunSecurityAudit(cfg.ConfigPath(), cfg.Security.OfflineOnly, auditOK, n),
		AuditEntries:  n,
		AuditChainOK:  auditOK,
		ActionsCount:  len(planner.AllowedActions()),
	}
}

// FormatMarkdown renders a secret-redacted Markdown diagnostic report.
func (r DiagnosticReport) FormatMarkdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# RS System & Security Diagnostic Report\n\n")
	fmt.Fprintf(&b, "- **Generated:** `%s`\n", r.GeneratedAt)
	fmt.Fprintf(&b, "- **RS Version:** `v%s` (%d typed actions, offline=%v, telemetry=OFF)\n", r.RSVersion, r.ActionsCount, r.OfflineOnly)
	fmt.Fprintf(&b, "- **Security Score:** **%d / 100 (Grade %s)** — %d pass, %d warn, %d info\n",
		r.SecurityAudit.Score, r.SecurityAudit.Grade, r.SecurityAudit.Passed, r.SecurityAudit.Warnings, r.SecurityAudit.Infos)
	fmt.Fprintf(&b, "- **Audit Hash Chain:** `%v` (%d entries verified)\n\n", r.AuditChainOK, r.AuditEntries)

	hw := r.System.Hardware
	fmt.Fprintf(&b, "## System & Hardware\n\n")
	fmt.Fprintf(&b, "| Metric | Value |\n| --- | --- |\n")
	fmt.Fprintf(&b, "| OS | %s (`%s`) |\n", r.System.PrettyName, r.System.DistroID)
	fmt.Fprintf(&b, "| Kernel / Arch | `%s` / `%s` |\n", r.System.KernelVersion, r.System.Architecture)
	fmt.Fprintf(&b, "| Adapter / PkgMgr / Init | `%s` / `%s` / `%s` |\n", r.System.Profile.ID, r.System.PackageManager, r.System.InitSystem)
	fmt.Fprintf(&b, "| CPU | %s (%d cores) |\n", hw.CPUModel, hw.CPUCores)
	fmt.Fprintf(&b, "| RAM | %d / %d MB (%.1f%% used) |\n", hw.MemUsedMB, hw.MemTotalMB, hw.MemUsedPct)
	fmt.Fprintf(&b, "| Load Average | `%.2f / %.2f / %.2f` |\n", hw.LoadAvg1, hw.LoadAvg5, hw.LoadAvg15)
	fmt.Fprintf(&b, "| RS RSS | `%d MB` |\n\n", hw.RSProcessRSS)

	fmt.Fprintf(&b, "## Top Processes (RAM)\n\n")
	fmt.Fprintf(&b, "| PID | Name | RSS (MB) |\n| ---: | --- | ---: |\n")
	for _, p := range r.TopProcesses {
		fmt.Fprintf(&b, "| `%d` | `%s` | %.1f |\n", p.PID, p.Name, p.RSSMB)
	}
	fmt.Fprintf(&b, "\n## Security Posture Findings\n\n")
	for _, f := range r.SecurityAudit.Findings {
		icon := "INFO"
		if f.Status == "pass" {
			icon = "PASS"
		} else if f.Status == "warn" {
			icon = "WARN"
		}
		fmt.Fprintf(&b, "- **[%s] %s** — %s\n", icon, f.TitleEN, f.DetailEN)
	}

	out, _ := security.RedactSecrets(b.String())
	return out
}
