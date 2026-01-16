package domain

import "context"

type UserRepository interface {
	GetByID(ctx context.Context, id int64) (User, error)
	Upsert(ctx context.Context, user User) (User, error)
	AddBalance(ctx context.Context, id int64, delta int64) (User, error)
}

type LedgerRepository interface {
	Add(ctx context.Context, entry LedgerEntry) error
	ListByUser(ctx context.Context, userID int64, limit int) ([]LedgerEntry, error)
}