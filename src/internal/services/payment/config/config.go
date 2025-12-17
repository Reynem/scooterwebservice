package config

import (
	"fmt"

	"scooterwebservice/internal/transport/kafka/config"

	"github.com/ilyakaznacheev/cleanenv"
)

type GeoMapConfig struct {
	Address  string `env:"GRPC_ADDRESS" env-default:"localhost"`
	Port     int    `env:"GRPC_PORT" env-default:"50051"`
	LogLevel string `env:"LOG_LEVEL" env-default:"info"`

	UserServiceHost string `env:"USER_HOST" env-default:"localhost"`
	UserServicePort int    `env:"USER_PORT" env-default:"50052"`

	KafkaConfig config.KafkaConfig
}

func ParseConfig(path string) (*GeoMapConfig, error) {
	cfg := &GeoMapConfig{}

	if err := cleanenv.ReadConfig(path, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config %w", err)
	}

	return cfg, nil
}
