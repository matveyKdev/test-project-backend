package domain

import (
	"context"

	userdomain "test-project/internal/modules/user/domain"
)

type TaskRepository interface {
	ListActive(ctx context.Context) ([]Task, error)
	GetByID(ctx context.Context, id int64) (Task, error)
}

type CompletionRepository interface {
	Create(ctx context.Context, userID, taskID int64) error
}

type WalletRepository interface {
	AddBalance(ctx context.Context, id int64, delta int64) (userdomain.User, error)
	AddLedger(ctx context.Context, entry userdomain.LedgerEntry) error
}

type Tx interface {
	Tasks() TaskRepository
	Completions() CompletionRepository
	Wallet() WalletRepository
}

type TxManager interface {
	WithinTx(ctx context.Context, fn func(tx Tx) error) error
}
