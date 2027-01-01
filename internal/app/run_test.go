package app

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRun_RejectsInvalidCommand(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"MissingAction", []string{"migrate"}},
		{"UnknownCommand", []string{"reset"}},
		{"UnknownAction", []string{"migrate", "reset"}},
		{"ExtraArgument", []string{"migrate", "down", "all"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			ctx := t.Context()

			// Act
			err := Run(ctx, tc.args, Serve)

			// Assert
			require.ErrorContains(t, err, "usage:")
		})
	}
}

func TestRun_MigrationErrors(t *testing.T) {
	for _, tc := range []struct {
		name, password  string
		unset, canceled bool
	}{
		{"EmptyPassword", "", false, false},
		{"DatabaseNotConfigured", "", true, false},
		{"CanceledContext", "test", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			previous := slog.Default()
			t.Cleanup(func() { slog.SetDefault(previous) })
			for _, key := range []string{"POSTGRES_PASSWORD", "POSTGRES_DB", "POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_USER", "POSTGRES_SSL_MODE", "BGT_DATABASE_URL"} {
				t.Setenv(key, "")
				require.NoError(t, os.Unsetenv(key))
			}
			if !tc.unset {
				t.Setenv("POSTGRES_PASSWORD", tc.password)
			}

			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			// Act
			err := Run(ctx, []string{"migrate", "up"}, Serve)

			// Assert
			if tc.canceled {
				require.ErrorIs(t, err, context.Canceled)
				return
			}

			require.ErrorContains(t, err, "POSTGRES_PASSWORD")
		})
	}
}
