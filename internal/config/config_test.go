package config

import (
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"CONFIG_PATH", "HTTP_ADDR", "HTTP_READ_HEADER_TIMEOUT", "HTTP_READ_TIMEOUT", "HTTP_WRITE_TIMEOUT", "HTTP_IDLE_TIMEOUT", "HTTP_REQUEST_TIMEOUT", "HTTP_SHUTDOWN_TIMEOUT", "LOG_LEVEL", "LOG_FORMAT"} {
		name := "BGT_" + key
		t.Setenv(name, "")
		require.NoError(t, os.Unsetenv(name))
	}
}

func TestDefaults(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, Config{
		HTTP: HTTP{
			Addr:              ":8080",
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      15 * time.Second,
			IdleTimeout:       time.Minute,
			RequestTimeout:    5 * time.Second,
			ShutdownTimeout:   5 * time.Second,
		},
		Log: Log{Level: slog.LevelInfo, Format: "text"},
	}, cfg)
}

func TestOverrides(t *testing.T) {
	clearEnv(t)
	t.Setenv("BGT_HTTP_ADDR", "[::1]:9000")
	t.Setenv("BGT_HTTP_REQUEST_TIMEOUT", "750ms")
	t.Setenv("BGT_LOG_FORMAT", "json")
	t.Setenv("BGT_LOG_LEVEL", "debug")
	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, "[::1]:9000", cfg.HTTP.Addr)
	require.Equal(t, 750*time.Millisecond, cfg.HTTP.RequestTimeout)
	require.Equal(t, "json", cfg.Log.Format)
	require.Equal(t, slog.LevelDebug, cfg.Log.Level)
}

func TestInvalidConfig(t *testing.T) {
	clearEnv(t)
	for _, tc := range []struct{ key, value string }{
		{"HTTP_ADDR", "localhost"},
		{"HTTP_ADDR", ":65536"},
		{"HTTP_ADDR", ":0"},
		{"HTTP_READ_TIMEOUT", "5"},
		{"HTTP_IDLE_TIMEOUT", "-1s"},
		{"HTTP_REQUEST_TIMEOUT", "15s"},
		{"HTTP_SHUTDOWN_TIMEOUT", "0s"},
		{"LOG_FORMAT", "xml"},
		{"LOG_LEVEL", "bogus"},
	} {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			t.Setenv("BGT_"+tc.key, tc.value)
			_, err := Load()
			require.Error(t, err)
		})
	}
}

func TestDefaultYAML(t *testing.T) {
	clearEnv(t)
	t.Chdir(t.TempDir())
	require.NoError(t, os.Mkdir("configs", 0o700))
	require.NoError(t, os.WriteFile("configs/config.yaml", []byte("http:\n  addr: ':9090'\n  idle_timeout: 3m\nlog:\n  level: warn\n  format: json\n"), 0o600))
	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, ":9090", cfg.HTTP.Addr)
	require.Equal(t, 3*time.Minute, cfg.HTTP.IdleTimeout)
	require.Equal(t, 5*time.Second, cfg.HTTP.RequestTimeout)
	require.Equal(t, slog.LevelWarn, cfg.Log.Level)
	require.Equal(t, "json", cfg.Log.Format)

	t.Setenv("BGT_HTTP_ADDR", ":7070")
	t.Setenv("BGT_LOG_LEVEL", "info")
	cfg, err = Load()
	require.NoError(t, err)
	require.Equal(t, ":7070", cfg.HTTP.Addr)
	require.Equal(t, slog.LevelInfo, cfg.Log.Level)
	require.Equal(t, "json", cfg.Log.Format)
}

func TestConfigPath(t *testing.T) {
	clearEnv(t)
	t.Chdir(t.TempDir())
	t.Setenv("BGT_CONFIG_PATH", "custom.yaml")
	_, err := Load()
	require.ErrorIs(t, err, os.ErrNotExist)
	for _, body := range []string{"http: [", "http:\n  typo: 3s", "http:\n  idle_timeout: 0s", "{}\n---\n{}"} {
		require.NoError(t, os.WriteFile("custom.yaml", []byte(body), 0o600))
		_, err = Load()
		require.Error(t, err, body)
	}

	require.NoError(t, os.WriteFile("custom.yaml", []byte("http:\n  write_timeout: 30s"), 0o600))
	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, 30*time.Second, cfg.HTTP.WriteTimeout)
}

func TestRepositoryYAML(t *testing.T) {
	clearEnv(t)
	t.Setenv("BGT_CONFIG_PATH", "../../configs/config.yaml")
	_, err := Load()
	require.NoError(t, err)
}
