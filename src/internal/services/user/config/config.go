package config

import (
	"fmt"
	"scooterwebservice/pkg/database"

	"github.com/ilyakaznacheev/cleanenv"
)

type UserConfig struct {
	Address  string `env:"GRPC_ADDRESS" env-default:"localhost"`
	Port     int    `env:"GRPC_PORT" env-default:"50051"`
	LogLevel string `env:"LOG_LEVEL" env-default:"info"`

	SecretKey      string `env:"SECRET" env-default:"verysecretkey"`
	SecretInternal string `env:"SECRET_INTERNAL" env-default:"verysecretkey"`

	PostgresConfig database.Config
}

func ParseConfig(path string) (*UserConfig, error) {
	cfg := &UserConfig{}

	if err := cleanenv.ReadConfig(path, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config %w", err)
	}

	return cfg, nil
}
