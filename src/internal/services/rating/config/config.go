package config

import (
	"fmt"
	"scooterwebservice/pkg/cache"
	"scooterwebservice/pkg/database"

	"scooterwebservice/internal/transport/kafka/config"

	"github.com/ilyakaznacheev/cleanenv"
)

type RatingConfig struct {
	Address  string `env:"GRPC_ADDRESS" env-default:"localhost"`
	Port     int    `env:"GRPC_PORT" env-default:"50051"`
	LogLevel string `env:"LOG_LEVEL" env-default:"info"`

	PostgresConfig database.Config
	RedisConfig    cache.RedisConfig
	KafkaConfig    config.KafkaConfig
}

func ParseConfig(path string) (*RatingConfig, error) {
	cfg := &RatingConfig{}

	if err := cleanenv.ReadConfig(path, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config %w", err)
	}

	return cfg, nil
}
