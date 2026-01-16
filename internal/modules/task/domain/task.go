package domain

import "time"

type Task struct {
	ID          int64     `json:"id" db:"id"`
	Title       string    `json:"title" db:"title"`
	Description string    `json:"description" db:"description"`
	Points      int64     `json:"points" db:"points"`
	IsActive    bool      `json:"isActive" db:"is_active"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

type CompletionResult struct {
	TaskID  int64 `json:"taskId"`
	Points  int64 `json:"points"`
	Balance int64 `json:"balance"`
}
