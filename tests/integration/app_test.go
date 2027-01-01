//go:build integration

package integration

import (
	"context"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"board-game-tracker/internal/app"
)

func runAPI(t *testing.T, args ...string) (bool, error) {
	t.Helper()
	previous := slog.Default()
	t.Cleanup(func() { slog.SetDefault(previous) })
	started := false
	err := app.Run(t.Context(), args, func(_ context.Context, _ *http.Server, _ time.Duration) error {
		started = true

		return nil
	})

	return started, err
}

func TestRun_MigrationCommands(t *testing.T) {
	for _, tc := range []struct {
		name, command                 string
		applied, wantGames, wantError bool
	}{
		{"StatusLeavesSchemaUnchanged", "status", false, false, false},
		{"DownWithoutAppliedVersions", "down", false, false, true},
		{"UpCreatesGames", "up", false, true, false},
		{"DownDropsGames", "down", true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			db := openDB(t)
			t.Setenv("DB_AUTO_MIGRATE", "true")
			if tc.applied {
				_, err := runAPI(t, "migrate", "up")
				require.NoError(t, err)
			}

			// Act
			started, err := runAPI(t, "migrate", tc.command)

			// Assert
			require.False(t, started)
			if tc.wantError {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			var exists bool
			require.NoError(t, db.QueryRowContext(t.Context(), "SELECT to_regclass('games') IS NOT NULL").Scan(&exists))
			require.Equal(t, tc.wantGames, exists)
		})
	}
}

func TestRun_AutoMigrateDisabled(t *testing.T) {
	// Arrange
	db := openDB(t)
	t.Setenv("DB_AUTO_MIGRATE", "false")

	// Act
	started, err := runAPI(t)

	// Assert
	require.NoError(t, err)
	require.True(t, started)
	var untouched bool
	require.NoError(t, db.QueryRowContext(t.Context(), "SELECT to_regclass('goose_db_version') IS NULL AND to_regclass('games') IS NULL").Scan(&untouched))
	require.True(t, untouched)
}

func TestRun_MigrationFailurePreventsStartup(t *testing.T) {
	// Arrange
	db := openDB(t)
	t.Setenv("DB_AUTO_MIGRATE", "true")
	_, err := db.ExecContext(t.Context(), "CREATE TABLE games (id int)")
	require.NoError(t, err)

	// Act
	started, err := runAPI(t)

	// Assert
	require.ErrorContains(t, err, "database migration")
	require.False(t, started)
}

func TestRun_RestartPreservesGames(t *testing.T) {
	// Arrange
	db := openDB(t)
	t.Setenv("DB_AUTO_MIGRATE", "true")
	started, err := runAPI(t)
	require.NoError(t, err)
	require.True(t, started)
	_, err = db.ExecContext(t.Context(), "INSERT INTO games (name) VALUES ('Test')")
	require.NoError(t, err)

	// Act
	started, err = runAPI(t)

	// Assert
	require.NoError(t, err)
	require.True(t, started)
	var count int
	require.NoError(t, db.QueryRowContext(t.Context(), "SELECT count(*) FROM games").Scan(&count))
	require.Equal(t, 1, count)
}
