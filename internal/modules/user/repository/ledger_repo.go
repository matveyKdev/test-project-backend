package repository

import (
	"context"
	"encoding/json"

	userdomain "test-project/internal/modules/user/domain"
	"test-project/pkg/database"
)

type LedgerRepo struct {
	db database.DB
}

func NewLedgerRepo(db database.DB) *LedgerRepo {
	return &LedgerRepo{db: db}
}

func (r *LedgerRepo) Add(ctx context.Context, entry userdomain.LedgerEntry) error {
	metaJSON, err := json.Marshal(entry.Meta)
	if err != nil {
		return err
	}

	_, err = r.db.Exec(ctx, `
		INSERT INTO ledger (id, user_id, action, amount, meta)
		VALUES ($1, $2, $3, $4, $5)
	`, entry.ID, entry.UserID, entry.Action, entry.Amount, metaJSON)
	return err
}

func (r *LedgerRepo) ListByUser(ctx context.Context, userID int64, limit int) ([]userdomain.LedgerEntry, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, action, amount, meta, created_at
		FROM ledger
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []userdomain.LedgerEntry
	for rows.Next() {
		var entry userdomain.LedgerEntry
		var metaBytes []byte
		if err := rows.Scan(
			&entry.ID,
			&entry.UserID,
			&entry.Action,
			&entry.Amount,
			&metaBytes,
			&entry.CreatedAt,
		); err != nil {
			return nil, err
		}

		if len(metaBytes) > 0 {
			var meta map[string]any
			if err := json.Unmarshal(metaBytes, &meta); err != nil {
				return nil, err
			}
			entry.Meta = meta
		}

		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if entries == nil {
		entries = []userdomain.LedgerEntry{}
	}

	return entries, nil
}