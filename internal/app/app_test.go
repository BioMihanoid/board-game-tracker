package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"board-game-tracker/internal/config"
)

func TestNewServer(t *testing.T) {
	t.Parallel()

	addr := ":9090"
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)

	srv := NewServer(config.HTTP{
		Addr:              addr,
		ReadHeaderTimeout: 2 * time.Second,
		ReadTimeout:       3 * time.Second,
		WriteTimeout:      4 * time.Second,
		IdleTimeout:       6 * time.Second,
		RequestTimeout:    time.Second,
	})
	srv.Handler.ServeHTTP(rec, req)

	assert.Equal(t, addr, srv.Addr)
	assert.NotNil(t, srv.Handler)
	assert.Equal(t, 2*time.Second, srv.ReadHeaderTimeout)
	assert.Equal(t, 3*time.Second, srv.ReadTimeout)
	assert.Equal(t, 4*time.Second, srv.WriteTimeout)
	assert.Equal(t, 6*time.Second, srv.IdleTimeout)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestServe_ListenError(t *testing.T) {
	t.Parallel()

	srv := &http.Server{Addr: "127.0.0.1:-1"}
	ctx := context.Background()
	shutdownTimeout := time.Second

	err := Serve(ctx, srv, shutdownTimeout)

	require.Error(t, err)
}

func TestServe_ShutdownOnContextCancel(t *testing.T) {
	t.Parallel()

	srv := NewServer(config.HTTP{Addr: "127.0.0.1:0", RequestTimeout: time.Second})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	go func() {
		done <- Serve(ctx, srv, time.Second)
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("server did not shut down in time")
	}
}
