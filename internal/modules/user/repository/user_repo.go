package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	sharedomain "test-project/internal/shared/domain"
	userdomain "test-project/internal/modules/user/domain"
	"test-project/pkg/database"
)

type UserRepo struct {
	db database.DB
}

func NewUserRepo(db database.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) GetByID(ctx context.Context, id int64) (userdomain.User, error) {
	row := r.db.QueryRow(ctx, `SELECT id, balance, created_at, updated_at FROM users WHERE id = $1`, id)

	var user userdomain.User
	if err := row.Scan(&user.ID, &user.Balance, &user.CreatedAt, &user.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return userdomain.User{}, sharedomain.ErrNotFound
		}
		return userdomain.User{}, err
	}

	return user, nil
}

func (r *UserRepo) Upsert(ctx context.Context, user userdomain.User) (userdomain.User, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO users (id, balance)
		VALUES ($1, $2)
		ON CONFLICT (id) DO UPDATE
		SET updated_at = NOW()
		RETURNING id, balance, created_at, updated_at
	`, user.ID, user.Balance)

	var result userdomain.User
	if err := row.Scan(&result.ID, &result.Balance, &result.CreatedAt, &result.UpdatedAt); err != nil {
		return userdomain.User{}, err
	}

	return result, nil
}

func (r *UserRepo) AddBalance(ctx context.Context, id int64, delta int64) (userdomain.User, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE users
		SET balance = balance + $2,
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, balance, created_at, updated_at
	`, id, delta)

	var user userdomain.User
	if err := row.Scan(&user.ID, &user.Balance, &user.CreatedAt, &user.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return userdomain.User{}, sharedomain.ErrNotFound
		}
		return userdomain.User{}, err
	}

	return user, nil
}