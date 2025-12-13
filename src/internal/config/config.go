package config

import (
	"fmt"
	"scooterwebservice/pkg/cache"
	"scooterwebservice/pkg/database"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Environment string `env:"ENV" env-default:"dev"`
	RatingPort  int    `env:"RATING_PORT" env-default:"50051"`
	LogLevel    string `env:"LOG_LEVEL" env-default:"info"`

	PostgresConfig database.Config
	RedisConfig    cache.RedisConfig
}

func ParseConfig(path string) (*Config, error) {
	cfg := &Config{}

	if err := cleanenv.ReadConfig(path, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config %w", err)
	}

	return cfg, nil
}
