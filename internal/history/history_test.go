package history

import (
	"path/filepath"
	"testing"
)

func TestAuditHashChainAndTamperDetection(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	s, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	for i := 0; i < 4; i++ {
		if _, err := s.AppendAudit("execute", "sys.hardware.info", "plan-x", "read_only", "ok", "test entry api_key=SECRETVALUE123", nil); err != nil {
			t.Fatal(err)
		}
	}

	// Verify secret redaction before DB storage.
	evts, err := s.List(10, "")
	if err != nil || len(evts) != 4 {
		t.Fatalf("expected 4 events, got %d err=%v", len(evts), err)
	}
	for _, e := range evts {
		if e.Summary == "test entry api_key=SECRETVALUE123" {
			t.Fatalf("secret leaked into SQLite audit log: %q", e.Summary)
		}
	}

	// Intact chain passes verification.
	if n, err := s.VerifyChain(); err != nil || n != 4 {
		t.Fatalf("expected valid chain of 4, got n=%d err=%v", n, err)
	}

	// Simulate an attacker silently tampering with row #2 directly in SQLite!
	if _, err := s.db.Exec(`UPDATE audit_events SET summary = 'forged record' WHERE id = 2`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.VerifyChain(); err == nil {
		t.Fatal("expected VerifyChain to detect tampering on row #2!")
	}
}
