package config

import (
	"grow-together/pkg/log/sl"
	"grow-together/pkg/validate"
	"log/slog"
	"os"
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
	DatabaseURL string `yaml:"-"`
	Env         Env    `yaml:"env" env:"ENV" required:"true"`
	Server      Server `yaml:"http" required:"true"`
}

type Server struct {
	Address     string        `yaml:"address" env:"HTTP_ADDRESS" required:"true"`
	Timeout     time.Duration `yaml:"timeout" default:"4s"`
	IdleTimeout time.Duration `yaml:"idle_timeout" default:"60s"`
}

// MustLoad loads config to a new Config instance and return it
func MustLoad() *Config {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		slog.Warn("cannot load .env", sl.Err(err))
	}

	configPath := os.Getenv("CONFIG_PATH")

	if configPath == "" {
		slog.Error("missed CONFIG_PATH environment variable")
		os.Exit(1)
	}

	var err error
	if _, err = os.Stat(configPath); os.IsNotExist(err) { //nolint:gosec // CONFIG_PATH is supplied by the process operator.
		slog.Error("config file does not exist", slog.String("path", configPath))
		os.Exit(1)
	}

	var config Config

	if err = cleanenv.ReadConfig(configPath, &config); err != nil {
		slog.Error("cannot read config", sl.Err(err))
		os.Exit(1)
	}

	if err = validate.Struct(&config); err != nil {
		slog.Error("missing config fields", sl.Err(err))
		os.Exit(1)
	}

	config.DatabaseURL = os.Getenv("DATABASE_URL")
	return &config
}

func Empty() *Config {
	return &Config{}
}
