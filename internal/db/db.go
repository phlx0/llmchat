package db

import (
	"database/sql"
	"time"

	_ "modernc.org/sqlite"
)

type Conversation struct {
	ID        int64
	Title     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Message struct {
	Role     string
	Content  string
	Thinking string
}

func Init(path string) (*sql.DB, error) {
	database, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err = database.Exec(`PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000;`); err != nil {
		return nil, err
	}
	_, err = database.Exec(`
		CREATE TABLE IF NOT EXISTS conversations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		);
		CREATE TABLE IF NOT EXISTS messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			conversation_id INTEGER NOT NULL,
			role TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME NOT NULL,
			FOREIGN KEY (conversation_id) REFERENCES conversations(id)
		);
		CREATE INDEX IF NOT EXISTS idx_messages_conv ON messages(conversation_id);
	`)
	if err != nil {
		return nil, err
	}
	_, _ = database.Exec(`ALTER TABLE messages ADD COLUMN thinking TEXT NOT NULL DEFAULT ''`)
	return database, nil
}

func CreateConversation(database *sql.DB, title string) (int64, error) {
	now := time.Now()
	result, err := database.Exec(
		"INSERT INTO conversations (title, created_at, updated_at) VALUES (?, ?, ?)",
		title, now, now,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func ListConversations(database *sql.DB) ([]Conversation, error) {
	rows, err := database.Query("SELECT id, title, created_at, updated_at FROM conversations ORDER BY updated_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var convs []Conversation
	for rows.Next() {
		var c Conversation
		if err := rows.Scan(&c.ID, &c.Title, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		convs = append(convs, c)
	}
	return convs, nil
}

func GetMessages(database *sql.DB, convID int64) ([]Message, error) {
	rows, err := database.Query(
		"SELECT role, content, thinking FROM messages WHERE conversation_id = ? ORDER BY created_at ASC",
		convID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var msgs []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.Role, &m.Content, &m.Thinking); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, nil
}

func SaveMessage(database *sql.DB, convID int64, role, content, thinking string) error {
	now := time.Now()
	_, err := database.Exec(
		"INSERT INTO messages (conversation_id, role, content, thinking, created_at) VALUES (?, ?, ?, ?, ?)",
		convID, role, content, thinking, now,
	)
	if err != nil {
		return err
	}
	_, err = database.Exec("UPDATE conversations SET updated_at = ? WHERE id = ?", now, convID)
	return err
}

func UpdateTitle(database *sql.DB, id int64, title string) error {
	_, err := database.Exec("UPDATE conversations SET title = ? WHERE id = ?", title, id)
	return err
}

func DeleteConversation(database *sql.DB, id int64) error {
	if _, err := database.Exec("DELETE FROM messages WHERE conversation_id = ?", id); err != nil {
		return err
	}
	_, err := database.Exec("DELETE FROM conversations WHERE id = ?", id)
	return err
}
