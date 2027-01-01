//go:build integration

package integration

import (
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"board-game-tracker/internal/config"
	"board-game-tracker/internal/repository/postgres"
)

// openDB creates a temporary schema for this test and its subsequent connections.
// It changes PGOPTIONS, so it must not be used in parallel tests.
func openDB(t *testing.T) *sql.DB {
	t.Helper()
	ctx := t.Context()
	cfg, err := config.Load()
	require.NoError(t, err)
	require.NotEmpty(t, cfg.Database.Password)
	admin, err := postgres.Open(ctx, cfg.Database)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, admin.Close()) })

	schema := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	_, err = admin.ExecContext(ctx, "CREATE SCHEMA "+pq.QuoteIdentifier(schema))
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := admin.Exec("DROP SCHEMA " + pq.QuoteIdentifier(schema) + " CASCADE")
		require.NoError(t, err)
	})

	t.Setenv("PGOPTIONS", "-c search_path="+schema)
	db, err := postgres.Open(ctx, cfg.Database)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	var current string
	require.NoError(t, db.QueryRowContext(ctx, "SELECT current_schema()").Scan(&current))
	require.Equal(t, schema, current)

	return db
}

func TestOpen_ConnectsToConfiguredDatabase(t *testing.T) {
	// Arrange
	db := openDB(t)
	cfg, err := config.Load()
	require.NoError(t, err)
	var user, name string

	// Act
	err = db.QueryRowContext(t.Context(), "SELECT current_user, current_database()").Scan(&user, &name)

	// Assert
	require.NoError(t, err)
	require.Equal(t, cfg.Database.User, user)
	require.Equal(t, cfg.Database.Name, name)
	require.Equal(t, cfg.Database.MaxOpenConns, db.Stats().MaxOpenConnections)
}

func TestOpen_ConnectionErrorHidesPassword(t *testing.T) {
	// Arrange
	cfg := config.Database{Host: "127.0.0.1", Port: 1, Name: "test", User: "alice", Password: "secret", SSLMode: "disable", ConnectTimeout: time.Second, MaxOpenConns: 2}

	// Act
	db, err := postgres.Open(t.Context(), cfg)

	// Assert
	require.Error(t, err)
	require.Nil(t, db)
	require.NotContains(t, err.Error(), "secret")
}
