package service

import (
	"context"
	"strings"

	"github.com/djordjenikolic960/taskforge/internal/domain"
	"github.com/google/uuid"
)

type TaskRepo interface {
	Create(ctx context.Context, id, userID, title string) error
	ListByUser(ctx context.Context, userID string) ([]domain.Task, error)
}

// // Keep a service-level task type (decoupled from repo implementation).
// type Task struct {
// 	ID        string
// 	Title     string
// 	Done      bool
// 	CreatedAt string // keep string for handler; or use time.Time if you prefer
// }

type TaskService struct {
	repo TaskRepo
}

func NewTaskService(repo TaskRepo) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) CreateTask(ctx context.Context, userID, title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return ErrInvalidPayload
	}
	return s.repo.Create(ctx, uuid.NewString(), userID, title)
}

func (s *TaskService) ListTasks(ctx context.Context, userID string) ([]domain.Task, error) {
	tasks, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	out := make([]domain.Task, 0, len(tasks))
	for _, t := range tasks {
		out = append(out, t)
	}
	return out, nil
}
