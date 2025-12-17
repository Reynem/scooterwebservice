package config

import (
	"fmt"
	"scooterwebservice/internal/transport/kafka/config"

	"github.com/ilyakaznacheev/cleanenv"
)

type GatewayConfig struct {
	Address  string `env:"HTTP_ADDRESS" env-default:"localhost"`
	Port     int    `env:"HTTP_PORT" env-default:"50051"`
	LogLevel string `env:"LOG_LEVEL" env-default:"info"`

	GeoMapServiceHost string `env:"MAP_HOST" env-default:"localhost"`
	GeoMapServicePort int    `env:"MAP_PORT" env-default:"50052"`
	GeoMapServicePath string `env:"MAP_PATH" env-default:"/map"`

	UserServiceHost string `env:"USER_HOST" env-default:"localhost"`
	UserServicePort int    `env:"USER_PORT" env-default:"50053"`

	UserRegisterPath string `env:"USER_REGISTER_PATH" env-default:"/user/register"`
	UserLoginPath    string `env:"USER_LOGIN_PATH" env-default:"/user/login"`
	UserProfilePath  string `env:"USER_PROFILE_PATH" env-default:"/user/profile"`

	RentalServiceHost string `env:"RENTAL_HOST" env-default:"localhost"`
	RentalServicePort int    `env:"RENTAL_PORT" env-default:"50054"`

	RentalReservePath string `env:"RENTAL_RESERVE_PATH" env-default:"/rental/reserve"`
	RentalStartPath   string `env:"RENTAL_START_PATH" env-default:"/rental/start"`
	RentalEndPath     string `env:"RENTAL_END_PATH" env-default:"/rental/end"`
	RentalActivePath  string `env:"RENTAL_ACTIVE_PATH" env-default:"/rental/active"`
	RentalHistoryPath string `env:"RENTAL_HISTORY_PATH" env-default:"/rental/history"`

	RatingPath string `env:"RATING_PATH" env-default:"/rental/rate"`

	KafkaConfig config.KafkaConfig
}

func ParseConfig(path string) (*GatewayConfig, error) {
	cfg := &GatewayConfig{}

	if err := cleanenv.ReadConfig(path, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config %w", err)
	}

	return cfg, nil
}
