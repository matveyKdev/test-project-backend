package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	sharedomain "test-project/internal/shared/domain"
	"test-project/pkg/database"
)

type CompletionRepo struct {
	db database.DB
}

func NewCompletionRepo(db database.DB) *CompletionRepo {
	return &CompletionRepo{db: db}
}

func (r *CompletionRepo) Create(ctx context.Context, userID, taskID int64) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO user_tasks (user_id, task_id, completed_at)
		VALUES ($1, $2, NOW())
	`, userID, taskID)
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return sharedomain.ErrAlreadyCompleted
		case "23503":
			return sharedomain.ErrNotFound
		}
	}

	return err
}