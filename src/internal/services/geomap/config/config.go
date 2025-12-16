package config

import (
	"fmt"
	"scooterwebservice/pkg/cache"

	"scooterwebservice/internal/transport/kafka/config"

	"github.com/ilyakaznacheev/cleanenv"
)

type GeoMapConfig struct {
	Address  string `env:"GRPC_ADDRESS" env-default:"localhost"`
	Port     int    `env:"GRPC_PORT" env-default:"50051"`
	LogLevel string `env:"LOG_LEVEL" env-default:"info"`

	ScooterServiceHost string `env:"SCOOTER_HOST" env-default:"localhost"`
	ScooterServicePort int    `env:"SCOOTER_PORT" env-default:"50052"`

	RatingServiceHost string `env:"RATING_HOST" env-default:"localhost"`
	RatingServicePort int    `env:"RATING_PORT" env-default:"50053"`

	RedisConfig cache.RedisConfig
	KafkaConfig config.KafkaConfig
}

func ParseConfig(path string) (*GeoMapConfig, error) {
	cfg := &GeoMapConfig{}

	if err := cleanenv.ReadConfig(path, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config %w", err)
	}

	return cfg, nil
}
