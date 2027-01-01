package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"board-game-tracker/internal/config"
)

func TestOpen_CanceledContext(t *testing.T) {
	t.Parallel()

	// Arrange
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	// Act
	_, err := Open(ctx, config.Database{ConnectTimeout: time.Second})

	// Assert
	require.ErrorIs(t, err, context.Canceled)
}

func TestConnectionConfig_PreservesConnectionSettings(t *testing.T) {
	t.Parallel()

	// Arrange
	cfg := config.Database{
		Host: "localhost", User: "alice", Password: "a@b#c", Port: 5433, Name: "collection", SSLMode: "verify-full",
		ConnectTimeout: 750 * time.Millisecond,
	}

	// Act
	got, err := connectionConfig(cfg)

	// Assert
	require.NoError(t, err)
	require.Equal(t, cfg.ConnectTimeout, got.ConnectTimeout)
	require.Equal(t, "verify-full", string(got.SSLMode))
	require.Equal(t, "a@b#c", got.Password)
}
