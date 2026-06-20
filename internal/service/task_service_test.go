package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/putraprima/golang-coolify/internal/domain"
)

// fakeRepo is a hand-written in-memory fake (no mocking framework).
type fakeRepo struct{ tasks []domain.Task }

func (f *fakeRepo) List(_ context.Context) ([]domain.Task, error) { return f.tasks, nil }

func (f *fakeRepo) Create(_ context.Context, title string) (domain.Task, error) {
	t := domain.Task{ID: uuid.New(), Title: title}
	f.tasks = append(f.tasks, t)
	return t, nil
}

func (f *fakeRepo) Get(_ context.Context, id uuid.UUID) (domain.Task, error) {
	for _, t := range f.tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return domain.Task{}, domain.ErrNotFound
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name    string
		title   string
		wantErr bool
	}{
		{"ok", "buy milk", false},
		{"empty", "   ", true},
	}
	svc := NewTaskService(&fakeRepo{})
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), tc.title)
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestListAndGet(t *testing.T) {
	svc := NewTaskService(&fakeRepo{})

	created, err := svc.Create(context.Background(), "write tests")
	require.NoError(t, err)

	got, err := svc.Get(context.Background(), created.ID)
	require.NoError(t, err)
	require.Equal(t, created.ID, got.ID)
	require.Equal(t, "write tests", got.Title)

	list, err := svc.List(context.Background())
	require.NoError(t, err)
	require.Len(t, list, 1)
}
