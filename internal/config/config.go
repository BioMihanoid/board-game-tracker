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
	HTTP HTTP `yaml:"http" env-prefix:"BGT_HTTP_"`
	Log  Log  `yaml:"log" env-prefix:"BGT_LOG_"`
}

// Log controls application logging.
type Log struct {
	Level  slog.Level `yaml:"level" env:"LEVEL"`
	Format string     `yaml:"format" env:"FORMAT"`
}

// HTTP defines server and request deadlines.
type HTTP struct {
	Addr              string        `yaml:"addr" env:"ADDR"`
	ReadHeaderTimeout time.Duration `yaml:"read_header_timeout" env:"READ_HEADER_TIMEOUT"`
	ReadTimeout       time.Duration `yaml:"read_timeout" env:"READ_TIMEOUT"`
	WriteTimeout      time.Duration `yaml:"write_timeout" env:"WRITE_TIMEOUT"`
	IdleTimeout       time.Duration `yaml:"idle_timeout" env:"IDLE_TIMEOUT"`
	RequestTimeout    time.Duration `yaml:"request_timeout" env:"REQUEST_TIMEOUT"`
	ShutdownTimeout   time.Duration `yaml:"shutdown_timeout" env:"SHUTDOWN_TIMEOUT"`
}

// Load applies defaults, YAML settings and environment overrides in that order.
func Load() (Config, error) {
	cfg := Config{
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

	if cfg.Log.Format != "text" && cfg.Log.Format != "json" {
		return Config{}, fmt.Errorf("BGT_LOG_FORMAT must be text or json")
	}

	if err := cfg.HTTP.validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (h HTTP) validate() error {
	_, port, err := net.SplitHostPort(h.Addr)
	if err != nil || strings.ContainsAny(h.Addr, " \t\n\r") {
		return fmt.Errorf("BGT_HTTP_ADDR must be host:port or :port")
	}

	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 {
		return fmt.Errorf("BGT_HTTP_ADDR port must be between 1 and 65535")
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
			return fmt.Errorf("BGT_HTTP_%s_TIMEOUT must be positive", v.name)
		}
	}

	if h.RequestTimeout >= h.WriteTimeout {
		return fmt.Errorf("BGT_HTTP_WRITE_TIMEOUT must exceed BGT_HTTP_REQUEST_TIMEOUT")
	}

	return nil
}

func readYAML(cfg *Config) error {
	path, explicit := os.LookupEnv("BGT_CONFIG_PATH")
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
