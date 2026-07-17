package models

import "time"

type QuestionStatus string

const (
	StatusPending  QuestionStatus = "pending"
	StatusRevealed QuestionStatus = "revealed"
)

type Question struct {
	ID         int64
	UserID     int64
	ShareToken string
	Title      string
	Content    string
	Answer     string
	RevealTime time.Time
	Status     QuestionStatus
	CreatedAt  time.Time
	RevealedAt *time.Time
}

func (q *Question) IsRevealed() bool {
	return q.Status == StatusRevealed
}

func (q *Question) TimeUntilReveal() time.Duration {
	return time.Until(q.RevealTime)
}
