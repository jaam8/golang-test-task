package config

import (
	"fmt"
	"golang-test-task/pkg/postgres"
	"golang-test-task/pkg/validator"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Port     string          `yaml:"port" env:"PORT"`
	Postgres postgres.Config `yaml:"postgres" env-prefix:"POSTGRES_"`
}

func New() (*Config, error) {
	var cfg Config

	// TODO: add env or flag with CONFIG_PATH where to get the config file for run in other environment
	if err := cleanenv.ReadConfig(".env", &cfg); err != nil {
		if err = cleanenv.ReadEnv(&cfg); err != nil {
			return nil, fmt.Errorf("read env vars: %w", err)
		}
	}

	if err := validator.Struct(cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
