package config

import "time"

type KafkaConfig struct {
	Brokers []string `env:"KAFKA_BROKERS" env-separator:","`
	GroupID string   `env:"KAFKA_GROUP_ID" env-default:"rating-service"`

	Topics   KafkaTopics
	Consumer KafkaConsumerConfig
}

type KafkaTopics struct {
	TripEvents   string `env:"KAFKA_TOPIC_TRIP"`
	RatingEvents string `env:"KAFKA_TOPIC_RATING"`
}

type KafkaConsumerConfig struct {
	MinBytes int           `env:"KAFKA_MIN_BYTES" env-default:"10000"`
	MaxBytes int           `env:"KAFKA_MAX_BYTES" env-default:"10000000"`
	MaxWait  time.Duration `env:"KAFKA_MAX_WAIT" env-default:"1s"`
}
