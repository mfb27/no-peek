package db

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"

	"github.com/mfb27/no-peek/models"
)

func Open(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	for _, pragma := range []string{
		"PRAGMA journal_mode = WAL",
		"PRAGMA busy_timeout = 5000",
		"PRAGMA foreign_keys = ON",
	} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, err
		}
	}

	return db, nil
}

// --- User operations ---

func CreateUser(db *sql.DB, username, email, passwordHash string) (int64, error) {
	now := time.Now().Format(time.RFC3339)
	result, err := db.Exec(
		"INSERT INTO users (username, email, password_hash, created_at) VALUES (?, ?, ?, ?)",
		username, email, passwordHash, now,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetUserByUsername(db *sql.DB, username string) (*models.User, error) {
	u := &models.User{}
	var createdAt string
	err := db.QueryRow(
		"SELECT id, username, email, password_hash, created_at FROM users WHERE username = ?",
		username,
	).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &createdAt)
	if err != nil {
		return nil, err
	}
	u.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	return u, nil
}

func GetUserByID(db *sql.DB, id int64) (*models.User, error) {
	u := &models.User{}
	var createdAt string
	err := db.QueryRow(
		"SELECT id, username, email, password_hash, created_at FROM users WHERE id = ?",
		id,
	).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &createdAt)
	if err != nil {
		return nil, err
	}
	u.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	return u, nil
}

// --- Question operations ---

func CreateQuestion(db *sql.DB, q *models.Question) (int64, error) {
	now := time.Now().Format(time.RFC3339)
	shareToken := uuid.New().String()
	result, err := db.Exec(
		`INSERT INTO questions (user_id, share_token, title, content, answer, reveal_time, status, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		q.UserID, shareToken, q.Title, q.Content, q.Answer,
		q.RevealTime.Format(time.RFC3339),
		string(q.Status),
		now,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetQuestionByID(db *sql.DB, id, userID int64) (*models.Question, error) {
	q := &models.Question{}
	var revealTime, createdAt string
	var revealedAt sql.NullString

	err := db.QueryRow(
		`SELECT id, user_id, share_token, title, content, answer, reveal_time, status, created_at, revealed_at
		 FROM questions WHERE id = ?`,
		id,
	).Scan(&q.ID, &q.UserID, &q.ShareToken, &q.Title, &q.Content, &q.Answer,
		&revealTime, &q.Status, &createdAt, &revealedAt)
	if err != nil {
		return nil, err
	}

	q.RevealTime, _ = time.Parse(time.RFC3339, revealTime)
	q.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	if revealedAt.Valid {
		t, _ := time.Parse(time.RFC3339, revealedAt.String)
		q.RevealedAt = &t
	}

	return q, nil
}

func GetQuestionByShareToken(db *sql.DB, token string) (*models.Question, error) {
	q := &models.Question{}
	var revealTime, createdAt string
	var revealedAt sql.NullString

	err := db.QueryRow(
		`SELECT id, user_id, share_token, title, content, answer, reveal_time, status, created_at, revealed_at
		 FROM questions WHERE share_token = ?`,
		token,
	).Scan(&q.ID, &q.UserID, &q.ShareToken, &q.Title, &q.Content, &q.Answer,
		&revealTime, &q.Status, &createdAt, &revealedAt)
	if err != nil {
		return nil, err
	}

	q.RevealTime, _ = time.Parse(time.RFC3339, revealTime)
	q.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	if revealedAt.Valid {
		t, _ := time.Parse(time.RFC3339, revealedAt.String)
		q.RevealedAt = &t
	}

	return q, nil
}

func ListQuestionsByUser(db *sql.DB, userID int64) ([]models.Question, error) {
	rows, err := db.Query(
		`SELECT id, user_id, share_token, title, content, answer, reveal_time, status, created_at, revealed_at
		 FROM questions WHERE user_id = ? ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var questions []models.Question
	for rows.Next() {
		var q models.Question
		var revealTime, createdAt string
		var revealedAt sql.NullString

		if err := rows.Scan(&q.ID, &q.UserID, &q.ShareToken, &q.Title, &q.Content, &q.Answer,
			&revealTime, &q.Status, &createdAt, &revealedAt); err != nil {
			return nil, err
		}

		q.RevealTime, _ = time.Parse(time.RFC3339, revealTime)
		q.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		if revealedAt.Valid {
			t, _ := time.Parse(time.RFC3339, revealedAt.String)
			q.RevealedAt = &t
		}

		questions = append(questions, q)
	}
	return questions, nil
}

func DeleteQuestion(db *sql.DB, id, userID int64) error {
	result, err := db.Exec(
		"DELETE FROM questions WHERE id = ? AND user_id = ?", id, userID,
	)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func UpdateQuestionStatus(db *sql.DB, id int64, newStatus string, revealedAt time.Time) error {
	_, err := db.Exec(
		"UPDATE questions SET status = ?, revealed_at = ? WHERE id = ?",
		newStatus, revealedAt.Format(time.RFC3339), id,
	)
	return err
}

func GetRevealableQuestions(db *sql.DB, batchSize int) ([]models.Question, error) {
	now := time.Now().Format(time.RFC3339)
	rows, err := db.Query(
		`SELECT id, user_id, title, content, answer, reveal_time, status, created_at
		 FROM questions WHERE status = 'pending' AND reveal_time <= ?
		 LIMIT ?`,
		now, batchSize,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var questions []models.Question
	for rows.Next() {
		var q models.Question
		var revealTime, createdAt string

		if err := rows.Scan(&q.ID, &q.UserID, &q.Title, &q.Content, &q.Answer,
			&revealTime, &q.Status, &createdAt); err != nil {
			return nil, err
		}

		q.RevealTime, _ = time.Parse(time.RFC3339, revealTime)
		q.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		questions = append(questions, q)
	}
	return questions, nil
}

// --- Follow operations ---

type QuestionWithMeta struct {
	ID         int64
	UserID     int64
	Username   string
	ShareToken string
	Title      string
	Content    string
	Answer     string
	RevealTime time.Time
	Status     string
	CreatedAt  time.Time
	RevealedAt *time.Time
	IsFollowed bool
}

func ListAllQuestions(db *sql.DB, currentUserID, offset, limit int64) ([]QuestionWithMeta, int64, error) {
	var total int64
	err := db.QueryRow("SELECT COUNT(*) FROM questions").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := db.Query(
		`SELECT q.id, q.user_id, u.username, q.share_token, q.title, q.content, q.answer,
		        q.reveal_time, q.status, q.created_at, q.revealed_at,
		        CASE WHEN f.user_id IS NOT NULL THEN 1 ELSE 0 END AS is_followed
		 FROM questions q
		 JOIN users u ON q.user_id = u.id
		 LEFT JOIN follows f ON q.id = f.question_id AND f.user_id = ?
		 ORDER BY q.created_at DESC
		 LIMIT ? OFFSET ?`,
		currentUserID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var questions []QuestionWithMeta
	for rows.Next() {
		var item QuestionWithMeta
		var revealTime, createdAt string
		var revealedAt sql.NullString
		var followed int

		if err := rows.Scan(&item.ID, &item.UserID, &item.Username, &item.ShareToken,
			&item.Title, &item.Content, &item.Answer, &revealTime, &item.Status,
			&createdAt, &revealedAt, &followed); err != nil {
			return nil, 0, err
		}

		item.RevealTime, _ = time.Parse(time.RFC3339, revealTime)
		item.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		item.IsFollowed = followed == 1
		if revealedAt.Valid {
			t, _ := time.Parse(time.RFC3339, revealedAt.String)
			item.RevealedAt = &t
		}

		questions = append(questions, item)
	}
	return questions, total, nil
}

func ListFollowedQuestions(db *sql.DB, userID, offset, limit int64) ([]QuestionWithMeta, int64, error) {
	var total int64
	err := db.QueryRow("SELECT COUNT(*) FROM follows WHERE user_id = ?", userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := db.Query(
		`SELECT q.id, q.user_id, u.username, q.share_token, q.title, q.content, q.answer,
		        q.reveal_time, q.status, q.created_at, q.revealed_at
		 FROM follows f
		 JOIN questions q ON f.question_id = q.id
		 JOIN users u ON q.user_id = u.id
		 WHERE f.user_id = ?
		 ORDER BY f.created_at DESC
		 LIMIT ? OFFSET ?`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var questions []QuestionWithMeta
	for rows.Next() {
		var item QuestionWithMeta
		var revealTime, createdAt string
		var revealedAt sql.NullString

		if err := rows.Scan(&item.ID, &item.UserID, &item.Username, &item.ShareToken,
			&item.Title, &item.Content, &item.Answer, &revealTime, &item.Status,
			&createdAt, &revealedAt); err != nil {
			return nil, 0, err
		}

		item.RevealTime, _ = time.Parse(time.RFC3339, revealTime)
		item.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		item.IsFollowed = true
		if revealedAt.Valid {
			t, _ := time.Parse(time.RFC3339, revealedAt.String)
			item.RevealedAt = &t
		}

		questions = append(questions, item)
	}
	return questions, total, nil
}

func FollowQuestion(db *sql.DB, userID, questionID int64) error {
	_, err := db.Exec(
		"INSERT OR IGNORE INTO follows (user_id, question_id) VALUES (?, ?)",
		userID, questionID,
	)
	return err
}

func UnfollowQuestion(db *sql.DB, userID, questionID int64) error {
	result, err := db.Exec(
		"DELETE FROM follows WHERE user_id = ? AND question_id = ?",
		userID, questionID,
	)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func IsFollowing(db *sql.DB, userID, questionID int64) (bool, error) {
	var count int
	err := db.QueryRow(
		"SELECT COUNT(*) FROM follows WHERE user_id = ? AND question_id = ?",
		userID, questionID,
	).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
