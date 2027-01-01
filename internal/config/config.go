// Package config loads and validates API settings at startup.
package config

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"go.yaml.in/yaml/v3"
)

// Config holds settings for one API process.
type Config struct {
	Database Database `yaml:"database"`
	HTTP     HTTP     `yaml:"http"`
	Log      Log      `yaml:"log"`
}

// Database shares connection settings with Compose. Credentials come only from the environment.
type Database struct {
	AutoMigrate    bool          `yaml:"auto_migrate" env:"DB_AUTO_MIGRATE"`
	Host           string        `yaml:"-" env:"POSTGRES_HOST"`
	Port           uint16        `yaml:"-" env:"POSTGRES_PORT"`
	User           string        `yaml:"-" env:"POSTGRES_USER"`
	Password       string        `yaml:"-" env:"POSTGRES_PASSWORD"`
	Name           string        `yaml:"-" env:"POSTGRES_DB"`
	SSLMode        string        `yaml:"-" env:"POSTGRES_SSL_MODE"`
	ConnectTimeout time.Duration `yaml:"connect_timeout" env:"DB_CONNECT_TIMEOUT"`
	MaxOpenConns   int           `yaml:"max_open_conns" env:"DB_MAX_OPEN_CONNS"`
	MaxIdleConns   int           `yaml:"max_idle_conns" env:"DB_MAX_IDLE_CONNS"`
}

func (db Database) validate() error {
	if db.ConnectTimeout <= 0 || db.MaxOpenConns < 1 || db.MaxIdleConns < 0 || db.MaxIdleConns > db.MaxOpenConns {
		return errors.New("invalid database timeout or connection pool limits")
	}

	if strings.TrimSpace(db.Host) == "" || db.Port == 0 || strings.TrimSpace(db.User) == "" || strings.TrimSpace(db.Name) == "" {
		return errors.New("PostgreSQL host, port, user and database must be set")
	}

	switch db.SSLMode {
	case "disable", "require", "verify-ca", "verify-full":
	default:
		return errors.New("invalid POSTGRES_SSL_MODE")
	}

	if strings.TrimSpace(db.Password) == "" {
		for _, key := range []string{"POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_DB", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_SSL_MODE"} {
			if _, set := os.LookupEnv(key); set {
				return errors.New("POSTGRES_PASSWORD is required when PostgreSQL is configured")
			}
		}
	}

	return nil
}

// Log controls application logging.
type Log struct {
	Level  slog.Level `yaml:"level" env:"LOG_LEVEL,BGT_LOG_LEVEL"`
	Format string     `yaml:"format" env:"LOG_FORMAT,BGT_LOG_FORMAT"`
}

// HTTP defines server and request deadlines.
type HTTP struct {
	Addr              string        `yaml:"addr" env:"HTTP_ADDR,BGT_HTTP_ADDR"`
	ReadHeaderTimeout time.Duration `yaml:"read_header_timeout" env:"HTTP_READ_HEADER_TIMEOUT,BGT_HTTP_READ_HEADER_TIMEOUT"`
	ReadTimeout       time.Duration `yaml:"read_timeout" env:"HTTP_READ_TIMEOUT,BGT_HTTP_READ_TIMEOUT"`
	WriteTimeout      time.Duration `yaml:"write_timeout" env:"HTTP_WRITE_TIMEOUT,BGT_HTTP_WRITE_TIMEOUT"`
	IdleTimeout       time.Duration `yaml:"idle_timeout" env:"HTTP_IDLE_TIMEOUT,BGT_HTTP_IDLE_TIMEOUT"`
	RequestTimeout    time.Duration `yaml:"request_timeout" env:"HTTP_REQUEST_TIMEOUT,BGT_HTTP_REQUEST_TIMEOUT"`
	ShutdownTimeout   time.Duration `yaml:"shutdown_timeout" env:"HTTP_SHUTDOWN_TIMEOUT,BGT_HTTP_SHUTDOWN_TIMEOUT"`
}

// Load applies defaults, YAML settings and environment overrides in that order.
func Load() (Config, error) {
	cfg := Config{
		Database: Database{
			AutoMigrate:    true,
			Host:           "127.0.0.1",
			Port:           5432,
			User:           "tracker",
			Name:           "tracker",
			SSLMode:        "disable",
			ConnectTimeout: 5 * time.Second,
			MaxOpenConns:   10,
			MaxIdleConns:   2,
		},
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
	}
	if err := readYAML(&cfg); err != nil {
		return Config{}, err
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse configuration: %w", err)
	}

	if _, set := os.LookupEnv("BGT_DATABASE_URL"); set {
		return Config{}, errors.New("replace BGT_DATABASE_URL with POSTGRES_* variables")
	}

	if _, set := os.LookupEnv("POSTGRES_SSL_MODE"); !set && cfg.Database.Host != "localhost" && !net.ParseIP(cfg.Database.Host).IsLoopback() {
		cfg.Database.SSLMode = "verify-full"
	}

	if err := cfg.Database.validate(); err != nil {
		return Config{}, err
	}

	if cfg.Log.Format != "text" && cfg.Log.Format != "json" {
		return Config{}, fmt.Errorf("LOG_FORMAT must be text or json")
	}

	if err := cfg.HTTP.validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (h HTTP) validate() error {
	_, port, err := net.SplitHostPort(h.Addr)
	if err != nil || strings.ContainsAny(h.Addr, " \t\n\r") {
		return fmt.Errorf("HTTP_ADDR must be host:port or :port")
	}

	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 {
		return fmt.Errorf("HTTP_ADDR port must be between 1 and 65535")
	}

	for _, v := range []struct {
		name  string
		value time.Duration
	}{
		{"READ_HEADER", h.ReadHeaderTimeout},
		{"READ", h.ReadTimeout},
		{"WRITE", h.WriteTimeout},
		{"IDLE", h.IdleTimeout},
		{"REQUEST", h.RequestTimeout},
		{"SHUTDOWN", h.ShutdownTimeout},
	} {
		if v.value <= 0 {
			return fmt.Errorf("HTTP_%s_TIMEOUT must be positive", v.name)
		}
	}

	if h.RequestTimeout >= h.WriteTimeout {
		return fmt.Errorf("HTTP_WRITE_TIMEOUT must exceed HTTP_REQUEST_TIMEOUT")
	}

	return nil
}

func readYAML(cfg *Config) error {
	path, explicit := os.LookupEnv("CONFIG_PATH")
	if !explicit {
		path, explicit = os.LookupEnv("BGT_CONFIG_PATH")
	}

	if !explicit {
		path = "configs/config.yaml"
	}

	file, err := os.Open(path)
	if !explicit && errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("open configuration: %w", err)
	}

	defer func() { _ = file.Close() }()

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(cfg); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}

	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return fmt.Errorf("expected a single YAML document in %s", path)
	}

	return nil
}
