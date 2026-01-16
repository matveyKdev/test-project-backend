package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "test-project/internal/modules/task/domain"
	"test-project/pkg/database"
)

type TxManager struct {
	pool *pgxpool.Pool
}

type txRepo struct {
	db database.DB
}

func NewTxManager(pool *pgxpool.Pool) *TxManager {
	return &TxManager{pool: pool}
}

func (m *TxManager) WithinTx(ctx context.Context, fn func(tx taskdomain.Tx) error) error {
	tx, err := m.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}

	repo := &txRepo{db: tx}
	if err := fn(repo); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	return tx.Commit(ctx)
}

func (r *txRepo) Tasks() taskdomain.TaskRepository {
	return NewTaskRepo(r.db)
}

func (r *txRepo) Completions() taskdomain.CompletionRepository {
	return NewCompletionRepo(r.db)
}

func (r *txRepo) Wallet() taskdomain.WalletRepository {
	return NewWalletRepo(r.db)
}