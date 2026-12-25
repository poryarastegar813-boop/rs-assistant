package osadapter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunSecurityAudit(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config.json")
	if err := os.WriteFile(cfgPath, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	posture := RunSecurityAudit(cfgPath, true, true, 12)
	if posture.Score < 0 || posture.Score > 100 {
		t.Fatalf("score out of range: %d", posture.Score)
	}
	if posture.Grade != "A" && posture.Grade != "B" && posture.Grade != "C" && posture.Grade != "D" {
		t.Fatalf("unexpected grade: %q", posture.Grade)
	}
	if len(posture.Findings) < 6 {
		t.Fatalf("expected >= 6 findings, got %d", len(posture.Findings))
	}
	text := posture.Format()
	if !strings.Contains(text, "RS Local Security Posture Audit") {
		t.Fatalf("unexpected formatted output: %s", text)
	}
	// Permissive config mode should trigger a warn finding.
	if err := os.Chmod(cfgPath, 0o644); err != nil {
		t.Fatal(err)
	}
	p2 := RunSecurityAudit(cfgPath, true, true, 12)
	foundWarn := false
	for _, f := range p2.Findings {
		if f.ID == "fs.rs_config_perm" && f.Status == "warn" {
			foundWarn = true
		}
	}
	if !foundWarn {
		t.Fatalf("expected fs.rs_config_perm warning for 0644 config file")
	}
}
