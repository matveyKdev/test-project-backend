package usecase

import (
	"context"

	userdomain "test-project/internal/modules/user/domain"
)

type Service struct {
	users  userdomain.UserRepository
	ledger userdomain.LedgerRepository
}

func NewService(users userdomain.UserRepository, ledger userdomain.LedgerRepository) *Service {
	return &Service{users: users, ledger: ledger}
}

func (s *Service) GetUser(ctx context.Context, userID int64) (userdomain.User, error) {
	return s.users.GetByID(ctx, userID)
}

func (s *Service) ListLedger(ctx context.Context, userID int64, limit int) ([]userdomain.LedgerEntry, error) {
	return s.ledger.ListByUser(ctx, userID, limit)
}