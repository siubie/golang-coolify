// Package postgres implements domain ports against Postgres using pgx.
package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/putraprima/golang-coolify/internal/domain"
)

// TaskRepository is a Postgres-backed implementation of domain.TaskRepository.
type TaskRepository struct {
	pool *pgxpool.Pool
}

// NewTaskRepository builds a TaskRepository over the given pool.
func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool}
}

// List returns all tasks ordered by ID.
func (r *TaskRepository) List(ctx context.Context) ([]domain.Task, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, title, done FROM tasks ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Task
	for rows.Next() {
		var t domain.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Done); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// Create inserts a task with the given title and returns the stored row.
func (r *TaskRepository) Create(ctx context.Context, title string) (domain.Task, error) {
	var t domain.Task
	err := r.pool.QueryRow(ctx,
		`INSERT INTO tasks (title) VALUES ($1) RETURNING id, title, done`, title,
	).Scan(&t.ID, &t.Title, &t.Done)
	return t, err
}

// Get returns the task with the given ID, or domain.ErrNotFound.
func (r *TaskRepository) Get(ctx context.Context, id uuid.UUID) (domain.Task, error) {
	var t domain.Task
	err := r.pool.QueryRow(ctx,
		`SELECT id, title, done FROM tasks WHERE id = $1`, id,
	).Scan(&t.ID, &t.Title, &t.Done)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, domain.ErrNotFound
	}
	return t, err
}
