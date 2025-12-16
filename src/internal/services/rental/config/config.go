package config

import (
	"fmt"
	"scooterwebservice/pkg/database"
	"time"

	"scooterwebservice/internal/transport/kafka/config"

	"github.com/ilyakaznacheev/cleanenv"
)

type RentalConfig struct {
	Address         string        `env:"GRPC_ADDRESS" env-default:"localhost"`
	Port            int           `env:"GRPC_PORT" env-default:"50051"`
	LogLevel        string        `env:"LOG_LEVEL" env-default:"info"`
	ReservationTTL  time.Duration `env:"RESERVATION_TTL" env-default:"10m"`
	PricePerMinute  float64       `env:"PRICE_PER_MINUTE" env-default:"8.5"`
	PriceBaseUnlock float64       `env:"PRICE_BASE_UNLOCK" env-default:"50.0"`

	PostgresConfig database.Config
	KafkaConfig    config.KafkaConfig
}

func ParseConfig(path string) (*RentalConfig, error) {
	cfg := &RentalConfig{}

	if err := cleanenv.ReadConfig(path, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config %w", err)
	}

	return cfg, nil
}
