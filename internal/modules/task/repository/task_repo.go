package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	taskdomain "test-project/internal/modules/task/domain"
	sharedomain "test-project/internal/shared/domain"
	"test-project/pkg/database"
)

type TaskRepo struct {
	db database.DB
}

func NewTaskRepo(db database.DB) *TaskRepo {
	return &TaskRepo{db: db}
}

func (r *TaskRepo) ListActive(ctx context.Context) ([]taskdomain.Task, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, title, description, points, is_active, created_at, updated_at
		FROM tasks
		WHERE is_active = TRUE
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []taskdomain.Task
	for rows.Next() {
		var task taskdomain.Task
		if err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Points,
			&task.IsActive,
			&task.CreatedAt,
			&task.UpdatedAt,
		); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *TaskRepo) GetByID(ctx context.Context, id int64) (taskdomain.Task, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, title, description, points, is_active, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`, id)

	var task taskdomain.Task
	if err := row.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Points,
		&task.IsActive,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return taskdomain.Task{}, sharedomain.ErrNotFound
		}
		return taskdomain.Task{}, err
	}

	return task, nil
}