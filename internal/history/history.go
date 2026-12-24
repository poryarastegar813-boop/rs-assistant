package history

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"github.com/rs-assistant/rs/internal/security"
)

// Event represents a single tamper-evident audit record.
type Event struct {
	ID         int64  `json:"id"`
	Timestamp  string `json:"timestamp"`
	Category   string `json:"category"` // analyze | approval | execute | rollback | security_anomaly | hard_block | model
	ActionID   string `json:"action_id,omitempty"`
	PlanID     string `json:"plan_id,omitempty"`
	RiskLevel  string `json:"risk_level,omitempty"`
	Status     string `json:"status"` // ok | blocked | denied | failed | rolled_back
	Summary    string `json:"summary"`
	DetailsJSON string `json:"details_json,omitempty"`
	PrevHash   string `json:"prev_hash"`
	EntryHash  string `json:"entry_hash"`
}

// SnapshotRecord tracks a reversible file backup created before mutation.
type SnapshotRecord struct {
	ID           string `json:"id"`
	PlanID       string `json:"plan_id"`
	OriginalPath string `json:"original_path"`
	BackupPath   string `json:"backup_path"`
	SHA256       string `json:"sha256"`
	CreatedAt    string `json:"created_at"`
	Restored     bool   `json:"restored"`
}

// Store persists hash-chained audit logs, consumed approval nonces, and rollback snapshots in SQLite WAL.
type Store struct {
	db *sql.DB
	mu sync.Mutex
}

// Open initializes (or opens) the SQLite database with restrictive 0600 permissions.
func Open(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		return nil, err
	}
	dsn := fmt.Sprintf("file:%s?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on", dbPath)
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1) // Serializes writes cleanly & minimizes RAM

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	_ = os.Chmod(dbPath, 0o600)
	return s, nil
}

// Close closes the underlying SQLite connection.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS audit_events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	timestamp TEXT NOT NULL,
	category TEXT NOT NULL,
	action_id TEXT NOT NULL DEFAULT '',
	plan_id TEXT NOT NULL DEFAULT '',
	risk_level TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	summary TEXT NOT NULL,
	details_json TEXT NOT NULL DEFAULT '{}',
	prev_hash TEXT NOT NULL,
	entry_hash TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS consumed_nonces (
	nonce TEXT PRIMARY KEY,
	plan_id TEXT NOT NULL,
	consumed_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS snapshots (
	id TEXT PRIMARY KEY,
	plan_id TEXT NOT NULL,
	original_path TEXT NOT NULL,
	backup_path TEXT NOT NULL,
	sha256 TEXT NOT NULL,
	created_at TEXT NOT NULL,
	restored INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_audit_time ON audit_events(id DESC);
CREATE INDEX IF NOT EXISTS idx_audit_plan ON audit_events(plan_id);
CREATE INDEX IF NOT EXISTS idx_snapshots_plan ON snapshots(plan_id);
`
	if _, err := s.db.Exec(schema); err != nil {
		return err
	}
	return s.migrateConversations()
}

func computeHash(prevHash, ts, cat, actionID, planID, risk, status, summary, details string) string {
	h := sha256.New()
	payload := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s|%s",
		prevHash, ts, cat, actionID, planID, risk, status, summary, details)
	h.Write([]byte(payload))
	return hex.EncodeToString(h.Sum(nil))
}

// AppendAudit redacts secrets and appends a SHA-256 hash-chained audit record.
func (s *Store) AppendAudit(category, actionID, planID, riskLevel, status, summary string, details map[string]any) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	safeSummary, _ := security.RedactSecrets(summary)
	detailsBytes := []byte("{}")
	if details != nil {
		if raw, err := json.Marshal(details); err == nil {
			red, _ := security.RedactSecrets(string(raw))
			detailsBytes = []byte(red)
		}
	}

	conn, err := s.db.Conn(context.Background())
	if err != nil {
		return Event{}, fmt.Errorf("acquire sqlite conn: %w", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(context.Background(), `BEGIN IMMEDIATE`); err != nil {
		return Event{}, fmt.Errorf("begin immediate: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = conn.ExecContext(context.Background(), `ROLLBACK`)
		}
	}()

	var prevHash string
	err = conn.QueryRowContext(context.Background(), `SELECT entry_hash FROM audit_events ORDER BY id DESC LIMIT 1`).Scan(&prevHash)
	if errors.Is(err, sql.ErrNoRows) {
		prevHash = "0000000000000000000000000000000000000000000000000000000000000000"
	} else if err != nil {
		return Event{}, fmt.Errorf("read last hash: %w", err)
	}

	ts := time.Now().UTC().Format(time.RFC3339Nano)
	entryHash := computeHash(prevHash, ts, category, actionID, planID, riskLevel, status, safeSummary, string(detailsBytes))

	res, err := conn.ExecContext(context.Background(), `
INSERT INTO audit_events (timestamp, category, action_id, plan_id, risk_level, status, summary, details_json, prev_hash, entry_hash)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ts, category, actionID, planID, riskLevel, status, safeSummary, string(detailsBytes), prevHash, entryHash)
	if err != nil {
		return Event{}, fmt.Errorf("insert audit event: %w", err)
	}
	if _, err := conn.ExecContext(context.Background(), `COMMIT`); err != nil {
		return Event{}, fmt.Errorf("commit audit event: %w", err)
	}
	committed = true
	id, _ := res.LastInsertId()
	return Event{
		ID:          id,
		Timestamp:   ts,
		Category:    category,
		ActionID:    actionID,
		PlanID:      planID,
		RiskLevel:   riskLevel,
		Status:      status,
		Summary:     safeSummary,
		DetailsJSON: string(detailsBytes),
		PrevHash:    prevHash,
		EntryHash:   entryHash,
	}, nil
}

// ConsumeNonce atomically records an approval nonce; returns error on replay.
func (s *Store) ConsumeNonce(nonce, planID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`INSERT INTO consumed_nonces (nonce, plan_id, consumed_at) VALUES (?, ?, ?)`,
		nonce, planID, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("approval nonce already consumed or invalid (replay blocked): %w", err)
	}
	return nil
}

// SaveSnapshot records metadata for a rollback file snapshot.
func (s *Store) SaveSnapshot(rec SnapshotRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`
INSERT INTO snapshots (id, plan_id, original_path, backup_path, sha256, created_at, restored)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		rec.ID, rec.PlanID, rec.OriginalPath, rec.BackupPath, rec.SHA256, rec.CreatedAt, 0)
	return err
}

// GetSnapshot loads a snapshot record by ID or PlanID.
func (s *Store) GetSnapshot(idOrPlanID string) (SnapshotRecord, error) {
	var rec SnapshotRecord
	var restored int
	err := s.db.QueryRow(`
SELECT id, plan_id, original_path, backup_path, sha256, created_at, restored
FROM snapshots WHERE id = ? OR plan_id = ? ORDER BY created_at DESC LIMIT 1`, idOrPlanID, idOrPlanID).
		Scan(&rec.ID, &rec.PlanID, &rec.OriginalPath, &rec.BackupPath, &rec.SHA256, &rec.CreatedAt, &restored)
	if err != nil {
		return SnapshotRecord{}, err
	}
	rec.Restored = restored != 0
	return rec, nil
}

// MarkSnapshotRestored flags a snapshot as already restored.
func (s *Store) MarkSnapshotRestored(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`UPDATE snapshots SET restored = 1 WHERE id = ?`, id)
	return err
}

// List returns the most recent audit events.
func (s *Store) List(limit int, search string) ([]Event, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	var rows *sql.Rows
	var err error
	if search != "" {
		like := "%" + search + "%"
		rows, err = s.db.Query(`
SELECT id, timestamp, category, action_id, plan_id, risk_level, status, summary, details_json, prev_hash, entry_hash
FROM audit_events
WHERE summary LIKE ? OR action_id LIKE ? OR category LIKE ? OR status LIKE ?
ORDER BY id DESC LIMIT ?`, like, like, like, like, limit)
	} else {
		rows, err = s.db.Query(`
SELECT id, timestamp, category, action_id, plan_id, risk_level, status, summary, details_json, prev_hash, entry_hash
FROM audit_events ORDER BY id DESC LIMIT ?`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []Event
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.Timestamp, &e.Category, &e.ActionID, &e.PlanID, &e.RiskLevel, &e.Status, &e.Summary, &e.DetailsJSON, &e.PrevHash, &e.EntryHash); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

// ListSnapshots lists stored rollback snapshots.
func (s *Store) ListSnapshots(limit int) ([]SnapshotRecord, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.db.Query(`
SELECT id, plan_id, original_path, backup_path, sha256, created_at, restored
FROM snapshots ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SnapshotRecord
	for rows.Next() {
		var r SnapshotRecord
		var restored int
		if err := rows.Scan(&r.ID, &r.PlanID, &r.OriginalPath, &r.BackupPath, &r.SHA256, &r.CreatedAt, &restored); err != nil {
			return nil, err
		}
		r.Restored = restored != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

// VerifyChain validates the entire SHA-256 hash chain from genesis to tip.
func (s *Store) VerifyChain() (int, error) {
	rows, err := s.db.Query(`
SELECT id, timestamp, category, action_id, plan_id, risk_level, status, summary, details_json, prev_hash, entry_hash
FROM audit_events ORDER BY id ASC`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	expectedPrev := "0000000000000000000000000000000000000000000000000000000000000000"
	count := 0
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.Timestamp, &e.Category, &e.ActionID, &e.PlanID, &e.RiskLevel, &e.Status, &e.Summary, &e.DetailsJSON, &e.PrevHash, &e.EntryHash); err != nil {
			return count, err
		}
		if e.PrevHash != expectedPrev {
			return count, fmt.Errorf("audit chain broken at id=%d: prev_hash mismatch", e.ID)
		}
		want := computeHash(e.PrevHash, e.Timestamp, e.Category, e.ActionID, e.PlanID, e.RiskLevel, e.Status, e.Summary, e.DetailsJSON)
		if e.EntryHash != want {
			return count, fmt.Errorf("audit chain tampered at id=%d: entry_hash mismatch", e.ID)
		}
		expectedPrev = e.EntryHash
		count++
	}
	return count, rows.Err()
}
