package repository

import (
	"context"

	userdomain "test-project/internal/modules/user/domain"
	userrepo "test-project/internal/modules/user/repository"
	"test-project/pkg/database"
)

type WalletRepo struct {
	users  *userrepo.UserRepo
	ledger *userrepo.LedgerRepo
}

func NewWalletRepo(db database.DB) *WalletRepo {
	return &WalletRepo{
		users:  userrepo.NewUserRepo(db),
		ledger: userrepo.NewLedgerRepo(db),
	}
}

func (r *WalletRepo) AddBalance(ctx context.Context, id int64, delta int64) (userdomain.User, error) {
	return r.users.AddBalance(ctx, id, delta)
}

func (r *WalletRepo) AddLedger(ctx context.Context, entry userdomain.LedgerEntry) error {
	return r.ledger.Add(ctx, entry)
}