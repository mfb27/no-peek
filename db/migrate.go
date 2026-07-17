package db

import (
	"database/sql"
	"strings"

	"github.com/google/uuid"
)

const schema = `
CREATE TABLE IF NOT EXISTS users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    username      TEXT    NOT NULL UNIQUE,
    email         TEXT    NOT NULL UNIQUE,
    password_hash TEXT    NOT NULL,
    created_at    TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS questions (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id       INTEGER NOT NULL REFERENCES users(id),
    share_token   TEXT,
    title         TEXT    NOT NULL,
    content       TEXT    NOT NULL,
    answer        TEXT    NOT NULL,
    reveal_time   TEXT    NOT NULL,
    status        TEXT    NOT NULL DEFAULT 'pending',
    created_at    TEXT    NOT NULL,
    revealed_at   TEXT    DEFAULT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
    id         TEXT PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id),
    created_at TEXT NOT NULL,
    expires_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS follows (
    user_id     INTEGER NOT NULL REFERENCES users(id),
    question_id INTEGER NOT NULL REFERENCES questions(id),
    created_at  TEXT    NOT NULL,
    PRIMARY KEY (user_id, question_id)
);

CREATE INDEX IF NOT EXISTS idx_questions_status_reveal ON questions(status, reveal_time);
CREATE INDEX IF NOT EXISTS idx_questions_user_id ON questions(user_id);
CREATE INDEX IF NOT EXISTS idx_follows_user_id ON follows(user_id);
`

func RunMigrations(db *sql.DB) error {
	if _, err := db.Exec(schema); err != nil {
		return err
	}

	// Add share_token column if it doesn't exist (for existing DBs)
	_, err := db.Exec(`ALTER TABLE questions ADD COLUMN share_token TEXT`)
	if err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		return err
	}

	// Create index on share_token (after column is guaranteed to exist)
	_, err = db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_questions_share_token ON questions(share_token)`)
	if err != nil {
		return err
	}

	// Populate share_token for any existing rows that lack one
	return populateExistingTokens(db)
}

func populateExistingTokens(database *sql.DB) error {
	rows, err := database.Query("SELECT id FROM questions WHERE share_token IS NULL")
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		token := uuid.New().String()
		if _, err := database.Exec("UPDATE questions SET share_token = ? WHERE id = ?", token, id); err != nil {
			return err
		}
	}
	return nil
}
