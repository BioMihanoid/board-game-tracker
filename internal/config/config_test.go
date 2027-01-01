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
	for _, name := range []string{
		"POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB", "POSTGRES_SSL_MODE",
		"DB_AUTO_MIGRATE", "DB_CONNECT_TIMEOUT", "DB_MAX_OPEN_CONNS", "DB_MAX_IDLE_CONNS", "BGT_DATABASE_URL",
		"CONFIG_PATH", "HTTP_ADDR", "HTTP_READ_HEADER_TIMEOUT", "HTTP_READ_TIMEOUT", "HTTP_WRITE_TIMEOUT",
		"HTTP_IDLE_TIMEOUT", "HTTP_REQUEST_TIMEOUT", "HTTP_SHUTDOWN_TIMEOUT", "LOG_LEVEL", "LOG_FORMAT",
		"BGT_CONFIG_PATH", "BGT_HTTP_ADDR", "BGT_HTTP_READ_HEADER_TIMEOUT", "BGT_HTTP_READ_TIMEOUT", "BGT_HTTP_WRITE_TIMEOUT",
		"BGT_HTTP_IDLE_TIMEOUT", "BGT_HTTP_REQUEST_TIMEOUT", "BGT_HTTP_SHUTDOWN_TIMEOUT", "BGT_LOG_LEVEL", "BGT_LOG_FORMAT",
	} {
		t.Setenv(name, "")
		require.NoError(t, os.Unsetenv(name))
	}
}

func TestDefaults(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, Config{
		Database: Database{AutoMigrate: true, Host: "127.0.0.1", Port: 5432, User: "tracker", Name: "tracker", SSLMode: "disable", ConnectTimeout: 5 * time.Second, MaxOpenConns: 10, MaxIdleConns: 2},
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
	t.Setenv("POSTGRES_USER", "alice")
	t.Setenv("POSTGRES_PASSWORD", "p@ss:/#")
	t.Setenv("POSTGRES_PORT", "5433")
	t.Setenv("POSTGRES_DB", "games")
	t.Setenv("POSTGRES_HOST", "db")
	t.Setenv("POSTGRES_SSL_MODE", "verify-full")
	t.Setenv("DB_MAX_OPEN_CONNS", "12")
	t.Setenv("BGT_HTTP_ADDR", ":1111")
	t.Setenv("HTTP_ADDR", "[::1]:9000")
	t.Setenv("HTTP_REQUEST_TIMEOUT", "750ms")
	t.Setenv("LOG_FORMAT", "json")
	t.Setenv("LOG_LEVEL", "debug")
	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, "alice", cfg.Database.User)
	require.Equal(t, "p@ss:/#", cfg.Database.Password)
	require.Equal(t, uint16(5433), cfg.Database.Port)
	require.Equal(t, "games", cfg.Database.Name)
	require.Equal(t, "db", cfg.Database.Host)
	require.Equal(t, "verify-full", cfg.Database.SSLMode)
	require.Equal(t, 12, cfg.Database.MaxOpenConns)
	require.Equal(t, "[::1]:9000", cfg.HTTP.Addr)
	require.Equal(t, 750*time.Millisecond, cfg.HTTP.RequestTimeout)
	require.Equal(t, "json", cfg.Log.Format)
	require.Equal(t, slog.LevelDebug, cfg.Log.Level)
}

func TestInvalidConfig(t *testing.T) {
	clearEnv(t)
	for _, tc := range []struct{ key, value string }{
		{"POSTGRES_PORT", "0"},
		{"POSTGRES_PORT", "65536"},
		{"POSTGRES_PASSWORD", ""},
		{"POSTGRES_USER", "alice"},
		{"POSTGRES_SSL_MODE", "bad"},
		{"BGT_DATABASE_URL", "legacy"},
		{"DB_AUTO_MIGRATE", "invalid"},
		{"DB_MAX_IDLE_CONNS", "11"},
		{"DB_CONNECT_TIMEOUT", "0s"},
		{"DB_MAX_OPEN_CONNS", "0"},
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
			t.Setenv(tc.key, tc.value)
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

	t.Setenv("HTTP_ADDR", ":7070")
	t.Setenv("LOG_LEVEL", "info")
	cfg, err = Load()
	require.NoError(t, err)
	require.Equal(t, ":7070", cfg.HTTP.Addr)
	require.Equal(t, slog.LevelInfo, cfg.Log.Level)
	require.Equal(t, "json", cfg.Log.Format)
}

func TestConfigPath(t *testing.T) {
	clearEnv(t)
	t.Chdir(t.TempDir())
	t.Setenv("CONFIG_PATH", "custom.yaml")
	_, err := Load()
	require.ErrorIs(t, err, os.ErrNotExist)
	for _, body := range []string{"database:\n  password: invalid", "http: [", "http:\n  typo: 3s", "http:\n  idle_timeout: 0s", "{}\n---\n{}"} {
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
	t.Setenv("CONFIG_PATH", "../../configs/config.yaml")
	_, err := Load()
	require.NoError(t, err)
}

func TestRemoteDatabaseTLS(t *testing.T) {
	clearEnv(t)
	t.Setenv("POSTGRES_HOST", "db.example.org")
	t.Setenv("POSTGRES_PASSWORD", "test")
	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, "verify-full", cfg.Database.SSLMode)
}

func TestLoad_AutoMigrate(t *testing.T) {
	for _, tc := range []struct {
		name     string
		override bool
	}{
		{"DisabledInYAML", false},
		{"EnvironmentOverridesYAML", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			clearEnv(t)
			t.Chdir(t.TempDir())
			t.Setenv("CONFIG_PATH", "settings.yaml")
			require.NoError(t, os.WriteFile("settings.yaml", []byte("database:\n  auto_migrate: false\n"), 0o600))
			if tc.override {
				t.Setenv("DB_AUTO_MIGRATE", "true")
			}

			// Act
			cfg, err := Load()

			// Assert
			require.NoError(t, err)
			require.Equal(t, tc.override, cfg.Database.AutoMigrate)
		})
	}
}
