// Package service holds the application use-cases / business logic.
package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/putraprima/golang-coolify/internal/domain"
)

// ErrEmptyTitle is returned when a task is created with a blank title.
var ErrEmptyTitle = errors.New("title must not be empty")

// TaskService implements the task use-cases.
type TaskService struct {
	repo domain.TaskRepository
}

// NewTaskService builds a TaskService backed by the given repository.
func NewTaskService(repo domain.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

// List returns all tasks.
func (s *TaskService) List(ctx context.Context) ([]domain.Task, error) {
	return s.repo.List(ctx)
}

// Create validates the title and persists a new task.
func (s *TaskService) Create(ctx context.Context, title string) (domain.Task, error) {
	if strings.TrimSpace(title) == "" {
		return domain.Task{}, ErrEmptyTitle
	}
	return s.repo.Create(ctx, title)
}

// Get returns the task with the given ID, or domain.ErrNotFound.
func (s *TaskService) Get(ctx context.Context, id uuid.UUID) (domain.Task, error) {
	return s.repo.Get(ctx, id)
}
