package config

import (
	"errors"
	"io/fs"

	"github.com/caarlos0/env/v11"
	"github.com/go-playground/validator/v10"
	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/errorsx"
	"github.com/joho/godotenv"
)

const envPrefix = "APP_"

func Load() (*Config, error) {
	// This copies .env into the process environment, skipping keys that are already set.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, errorsx.Wrap(err, "loading .env")
	}

	cfg := &Config{}
	if err := env.ParseWithOptions(cfg, env.Options{Prefix: envPrefix}); err != nil {
		return nil, errorsx.Wrap(err, "parsing env")
	}

	if err := validator.New(validator.WithRequiredStructEnabled()).Struct(cfg); err != nil {
		return nil, errorsx.Wrap(err, "validating config")
	}

	return cfg, nil
}
