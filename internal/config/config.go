package config

import (
	"context"
	"os"

	"github.com/Polilo-User/test-task-effective-mobile/internal/core/errors"
	"gopkg.in/yaml.v2"

	"github.com/go-playground/validator/v10"
)

const (
	ErrInvalidEnvironment = errors.Error("ENV is not set")
	ErrValidation         = errors.Error("invalid configuration")
	ErrEnvVars            = errors.Error("failed parsing env vars")
	ErrYAML               = errors.Error("failed parsing yaml config")
)

type Config struct {
	HTTPPort    string `env:"HTTP_PORT" yaml:"http_port"`
	PostgresDSN string `env:"POSTGRES_DSN" yaml:"postgres_dsn"`
}

func Load(ctx context.Context, DEBUG bool) (*Config, error) {
	cfg := &Config{}

	if err := loadFromYAML(cfg); err != nil {
		return nil, err
	}

	validate := validator.New()
	if err := validate.Struct(cfg); err != nil {
		return nil, ErrValidation.Wrap(err)
	}
	return cfg, nil
}

func loadFromYAML(cfg *Config) error {
	file, err := os.ReadFile("./.env/config.yaml")
	if err != nil {
		return ErrYAML.Wrap(err)
	}

	if err := yaml.Unmarshal(file, cfg); err != nil {
		return ErrYAML.Wrap(err)
	}

	return nil
}
