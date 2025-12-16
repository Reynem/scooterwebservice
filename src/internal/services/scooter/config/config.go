package config

import (
	"fmt"
	"scooterwebservice/internal/transport/kafka/config"
	"scooterwebservice/pkg/database"

	"github.com/ilyakaznacheev/cleanenv"
)

type ScooterConfig struct {
	Address  string `env:"GRPC_ADDRESS" env-default:"localhost"`
	Port     int    `env:"GRPC_PORT" env-default:"50051"`
	LogLevel string `env:"LOG_LEVEL" env-default:"info"`

	PostgresConfig database.Config
	KafkaConfig    config.KafkaConfig
}

func ParseConfig(path string) (*ScooterConfig, error) {
	cfg := &ScooterConfig{}

	if err := cleanenv.ReadConfig(path, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config %w", err)
	}

	return cfg, nil
}
