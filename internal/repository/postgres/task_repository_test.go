package postgres

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/putraprima/golang-coolify/internal/domain"
)

// startPostgres spins up an ephemeral Postgres, applies migrations/, and
// returns a connected pool. Tests skip when Docker is unavailable so that
// plain `go test` runs are never blocked.
func startPostgres(ctx context.Context, t *testing.T) *pgxpool.Pool {
	t.Helper()

	migrationsDir, err := filepath.Abs(filepath.Join("..", "..", "..", "migrations"))
	require.NoError(t, err)
	upSQL, err := os.ReadFile(filepath.Join(migrationsDir, "0001_init.up.sql"))
	require.NoError(t, err)

	container, err := tcpostgres.Run(ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("app"),
		tcpostgres.WithUsername("app"),
		tcpostgres.WithPassword("app"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		t.Skipf("skipping integration test, docker unavailable: %v", err)
	}
	t.Cleanup(func() {
		_ = container.Terminate(context.Background())
	})

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	_, err = pool.Exec(ctx, string(upSQL))
	require.NoError(t, err)

	return pool
}

func TestTaskRepository(t *testing.T) {
	ctx := context.Background()
	pool := startPostgres(ctx, t)
	repo := NewTaskRepository(pool)

	t.Run("create then get round-trips", func(t *testing.T) {
		created, err := repo.Create(ctx, "buy milk")
		require.NoError(t, err)
		require.NotEqual(t, uuid.Nil, created.ID)
		require.Equal(t, "buy milk", created.Title)
		require.False(t, created.Done)

		got, err := repo.Get(ctx, created.ID)
		require.NoError(t, err)
		require.Equal(t, created, got)
	})

	t.Run("list returns created tasks", func(t *testing.T) {
		before, err := repo.List(ctx)
		require.NoError(t, err)

		_, err = repo.Create(ctx, "walk dog")
		require.NoError(t, err)

		after, err := repo.List(ctx)
		require.NoError(t, err)
		require.Len(t, after, len(before)+1)
	})

	t.Run("get missing returns ErrNotFound", func(t *testing.T) {
		_, err := repo.Get(ctx, uuid.New())
		require.True(t, errors.Is(err, domain.ErrNotFound))
	})
}
