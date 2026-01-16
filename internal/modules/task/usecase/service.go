package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	taskdomain "test-project/internal/modules/task/domain"
	userdomain "test-project/internal/modules/user/domain"
)

var ErrTaskInactive = errors.New("task is inactive")

type Service struct {
	tasks taskdomain.TaskRepository
	tx    taskdomain.TxManager
}

func NewService(tasks taskdomain.TaskRepository, tx taskdomain.TxManager) *Service {
	return &Service{tasks: tasks, tx: tx}
}

func (s *Service) ListTasks(ctx context.Context) ([]taskdomain.Task, error) {
	return s.tasks.ListActive(ctx)
}

func (s *Service) CompleteTask(ctx context.Context, userID, taskID int64) (taskdomain.CompletionResult, error) {
	var result taskdomain.CompletionResult

	err := s.tx.WithinTx(ctx, func(tx taskdomain.Tx) error {
		task, err := tx.Tasks().GetByID(ctx, taskID)
		if err != nil {
			return err
		}
		if !task.IsActive {
			return ErrTaskInactive
		}

		if err := tx.Completions().Create(ctx, userID, taskID); err != nil {
			return err
		}

		user, err := tx.Wallet().AddBalance(ctx, userID, task.Points)
		if err != nil {
			return err
		}

		entry := userdomain.LedgerEntry{
			ID:     uuid.New(),
			UserID: userID,
			Action: "task_completed",
			Amount: task.Points,
			Meta: map[string]any{
				"task_id":    task.ID,
				"task_title": task.Title,
			},
		}
		if err := tx.Wallet().AddLedger(ctx, entry); err != nil {
			return err
		}

		result = taskdomain.CompletionResult{
			TaskID:  task.ID,
			Points:  task.Points,
			Balance: user.Balance,
		}

		return nil
	})
	if err != nil {
		return taskdomain.CompletionResult{}, err
	}

	return result, nil
}
