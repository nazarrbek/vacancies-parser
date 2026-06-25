package models

import "time"

type Task struct {
	ID           string     `json:"task_id"`
	Keywords     []string   `json:"keywords"`
	Area         int        `json:"area"`
	Pages        int        `json:"pages"`
	PerPage      int        `json:"per_page"`
	SendTelegram bool       `json:"send_telegram"`
	Status       string     `json:"status"` // pending, in_progress, completed, failed
	TotalFound   int        `json:"total_found"`
	Saved        int        `json:"saved"`
	Errors       int        `json:"errors"`
	StartedAt    time.Time  `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at"`
}
