package history

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/rs-assistant/rs/internal/security"
)

// Conversation represents a persisted multi-turn chat thread.
type Conversation struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// StoredMessage represents a single message inside a Conversation.
type StoredMessage struct {
	ID             int64  `json:"id"`
	ConversationID string `json:"conversation_id"`
	Role           string `json:"role"` // "user" | "assistant"
	Content        string `json:"content"`
	MetaJSON       string `json:"meta_json,omitempty"`
	CreatedAt      string `json:"created_at"`
}

func (s *Store) migrateConversations() error {
	schema := `
CREATE TABLE IF NOT EXISTS conversations (
	id TEXT PRIMARY KEY,
	title TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS messages (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	conversation_id TEXT NOT NULL,
	role TEXT NOT NULL,
	content TEXT NOT NULL,
	meta_json TEXT NOT NULL DEFAULT '{}',
	created_at TEXT NOT NULL,
	FOREIGN KEY(conversation_id) REFERENCES conversations(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_messages_conv ON messages(conversation_id, id ASC);
`
	_, err := s.db.Exec(schema)
	return err
}

// CreateConversation creates a new persistent chat thread.
func (s *Store) CreateConversation(title string) (Conversation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	id := "conv-" + hex.EncodeToString(buf)
	now := time.Now().UTC().Format(time.RFC3339)
	safeTitle, _ := security.RedactSecrets(title)
	if len([]rune(safeTitle)) > 52 {
		safeTitle = string([]rune(safeTitle)[:52]) + "…"
	}
	if safeTitle == "" {
		safeTitle = "New chat"
	}
	_, err := s.db.Exec(`INSERT INTO conversations (id, title, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		id, safeTitle, now, now)
	if err != nil {
		return Conversation{}, err
	}
	return Conversation{ID: id, Title: safeTitle, CreatedAt: now, UpdatedAt: now}, nil
}

// ListConversations lists recent chat threads.
func (s *Store) ListConversations(limit int) ([]Conversation, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := s.db.Query(`SELECT id, title, created_at, updated_at FROM conversations ORDER BY updated_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Conversation
	for rows.Next() {
		var c Conversation
		if err := rows.Scan(&c.ID, &c.Title, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// DeleteConversation removes a chat thread and its messages.
func (s *Store) DeleteConversation(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`DELETE FROM conversations WHERE id = ?`, id)
	return err
}

// AppendMessage stores a redacted message in a conversation and updates its timestamp.
func (s *Store) AppendMessage(convID, role, content, metaJSON string) (StoredMessage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	safeContent, _ := security.RedactSecrets(content)
	if metaJSON == "" {
		metaJSON = "{}"
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`INSERT INTO messages (conversation_id, role, content, meta_json, created_at) VALUES (?, ?, ?, ?, ?)`,
		convID, role, safeContent, metaJSON, now)
	if err != nil {
		return StoredMessage{}, fmt.Errorf("append message: %w", err)
	}
	_, _ = s.db.Exec(`UPDATE conversations SET updated_at = ? WHERE id = ?`, now, convID)
	id, _ := res.LastInsertId()
	return StoredMessage{
		ID:             id,
		ConversationID: convID,
		Role:           role,
		Content:        safeContent,
		MetaJSON:       metaJSON,
		CreatedAt:      now,
	}, nil
}

// ListMessages fetches messages for a conversation in chronological order.
func (s *Store) ListMessages(convID string, limit int) ([]StoredMessage, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := s.db.Query(`
SELECT id, conversation_id, role, content, meta_json, created_at
FROM messages WHERE conversation_id = ? ORDER BY id ASC LIMIT ?`, convID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StoredMessage
	for rows.Next() {
		var m StoredMessage
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.MetaJSON, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
