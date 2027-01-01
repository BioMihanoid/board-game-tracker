package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"board-game-tracker/internal/config"
)

func TestOpenFailure(t *testing.T) {
	t.Parallel()
	cfg := config.Database{Host: "127.0.0.1", Port: 1, Name: "test", User: "alice", Password: "secret", SSLMode: "disable", ConnectTimeout: time.Second, MaxOpenConns: 2}
	db, err := Open(t.Context(), cfg)
	require.Error(t, err)
	require.Nil(t, db)
	require.NotContains(t, err.Error(), "secret")

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = Open(ctx, cfg)
	require.ErrorIs(t, err, context.Canceled)
}

func TestOpenPostgres(t *testing.T) {
	if os.Getenv("TEST_POSTGRES") != "1" {
		t.Skip("set TEST_POSTGRES=1 and POSTGRES_* for integration tests")
	}

	cfg, err := config.Load()
	require.NoError(t, err)
	require.NotEmpty(t, cfg.Database.Password)
	db, err := Open(t.Context(), cfg.Database)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	require.Equal(t, cfg.Database.MaxOpenConns, db.Stats().MaxOpenConnections)
	var user, name string
	require.NoError(t, db.QueryRowContext(t.Context(), "SELECT current_user, current_database()").Scan(&user, &name))
	require.Equal(t, cfg.Database.User, user)
	require.Equal(t, cfg.Database.Name, name)
}

func TestConnectionConfig(t *testing.T) {
	t.Parallel()
	cfg := config.Database{
		Host: "localhost", User: "alice", Password: "a@b#c", Port: 5433, Name: "collection", SSLMode: "verify-full",
		ConnectTimeout: 750 * time.Millisecond,
	}
	got, err := connectionConfig(cfg)
	require.NoError(t, err)
	require.Equal(t, cfg.ConnectTimeout, got.ConnectTimeout)
	require.Equal(t, "verify-full", string(got.SSLMode))
	require.Equal(t, "a@b#c", got.Password)
}
