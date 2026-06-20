// Package domain holds the core entities and ports. It imports nothing from the
// service, repository, or transport layers.
package domain

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// ErrNotFound is returned by repositories when an entity does not exist.
var ErrNotFound = errors.New("not found")

// Task is the core entity of the reference vertical slice.
type Task struct {
	ID    uuid.UUID
	Title string
	Done  bool
}

// TaskRepository is a port. Implemented in internal/repository/postgres.
type TaskRepository interface {
	List(ctx context.Context) ([]Task, error)
	Create(ctx context.Context, title string) (Task, error)
	Get(ctx context.Context, id uuid.UUID) (Task, error)
}
