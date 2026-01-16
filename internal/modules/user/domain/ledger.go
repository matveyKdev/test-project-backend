package domain

import (
	"time"

	"github.com/google/uuid"
)

type LedgerEntry struct {
	ID        uuid.UUID      `json:"id" db:"id"`
	UserID    int64          `json:"userId" db:"user_id"`
	Action    string         `json:"action" db:"action"`
	Amount    int64          `json:"amount" db:"amount"`
	Meta      map[string]any `json:"meta" db:"meta"`
	CreatedAt time.Time      `json:"createdAt" db:"created_at"`
}
