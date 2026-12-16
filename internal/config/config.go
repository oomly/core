package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Env string

const (
	EnvLocal       Env = "local"
	EnvDevelopment Env = "dev"
	EnvProduction  Env = "prod"
)

type Config struct {
	DatabaseURL string `yaml:"-" env:"DATABASE_URL"`
	Env         Env    `yaml:"env" env:"ENV"`
	Server      Server `yaml:"http"`
}

type Server struct {
	Address     string        `yaml:"address" env:"HTTP_ADDRESS"`
	Timeout     time.Duration `yaml:"timeout"`
	IdleTimeout time.Duration `yaml:"idle_timeout"`
}

// Load reads the startup configuration and validates required settings.
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		slog.Warn("cannot load .env", slog.Any("error", err))
	}
	return load(os.Getenv("CONFIG_PATH"))
}

func load(path string) (*Config, error) {
	if path == "" {
		return nil, errors.New("CONFIG_PATH is required")
	}

	cfg := Config{Server: Server{
		Timeout:     4 * time.Second,
		IdleTimeout: 60 * time.Second,
	}}
	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}

	switch cfg.Env {
	case EnvLocal, EnvDevelopment, EnvProduction:
	case "":
		return nil, errors.New("ENV is required")
	default:
		return nil, fmt.Errorf("unsupported ENV %q (expected local, dev, or prod)", cfg.Env)
	}

	switch {
	case strings.TrimSpace(cfg.Server.Address) == "":
		return nil, errors.New("HTTP_ADDRESS is required")
	case strings.TrimSpace(cfg.DatabaseURL) == "":
		return nil, errors.New("DATABASE_URL is required")
	case cfg.Server.Timeout <= 0:
		return nil, errors.New("http.timeout must be positive")
	case cfg.Server.IdleTimeout <= 0:
		return nil, errors.New("http.idle_timeout must be positive")
	}

	return &cfg, nil
}
