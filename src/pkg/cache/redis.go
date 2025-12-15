package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const DOTS string = ":"

type RedisConfig struct {
	Host     string        `env:"REDIS_HOST" env-default:"localhost"`
	Port     string        `env:"REDIS_PORT" env-default:"6379"`
	Password string        `env:"REDIS_PASSWORD" env-default:""`
	User     string        `env:"REDIS_USER" env-default:"user"`
	DB       int           `env:"REDIS_DB" env-default:"0"`
	Timeout  time.Duration `env:"REDIS_TIMEOUT" env-default:"10s"`
	TTL      time.Duration `env:"REDIS_TTL_MIN" env-default:"5m"`
}

type Redis struct {
	client *redis.Client
	config RedisConfig
}

func NewRedis(cfg RedisConfig) (*Redis, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Host + DOTS + cfg.Port,
		Password:     cfg.Password,
		DB:           cfg.DB,
		Username:     cfg.User,
		ReadTimeout:  cfg.Timeout,
		WriteTimeout: cfg.Timeout,
	})

	cmd := client.Ping(context.Background())
	if err := cmd.Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &Redis{
		client: client,
		config: cfg,
	}, nil
}

func (r *Redis) Get(ctx context.Context, key string) (string, error) {
	val, err := r.client.Get(ctx, key).Result()

	if err == redis.Nil {
		return "", fmt.Errorf("key %s not found", key)
	}

	return val, err
}

func (r *Redis) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

func (r *Redis) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

func (r *Redis) HealthCheck(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

func (r *Redis) Close() error {
	return r.client.Close()
}

// --- Geo ---

func (r *Redis) GeoAdd(ctx context.Context, key string, longitude, latitude float64, member string) error {
	return r.client.GeoAdd(ctx, key, &redis.GeoLocation{
		Name:      member,
		Longitude: longitude,
		Latitude:  latitude,
	}).Err()
}

func (r *Redis) GeoRadius(ctx context.Context, key string, longitude, latitude, radius float64) ([]string, error) {
	query := &redis.GeoRadiusQuery{
		Radius:      radius,
		Unit:        "m",
		WithCoord:   false,
		WithDist:    false,
		WithGeoHash: false,
		Count:       100,
		Sort:        "ASC",
	}

	locations, err := r.client.GeoRadius(ctx, key, longitude, latitude, query).Result()
	if err != nil {
		return nil, err
	}

	members := make([]string, len(locations))
	for i, loc := range locations {
		members[i] = loc.Name
	}

	return members, nil
}

func (r *Redis) GeoRemove(ctx context.Context, key, member string) error {
	return r.client.ZRem(ctx, key, member).Err()
}

func (r *Redis) GeoPos(ctx context.Context, key string, members ...string) ([]*redis.GeoPos, error) {
	return r.client.GeoPos(ctx, key, members...).Result()
}

func (r *Redis) SetJSON(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	jsonData, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return r.Set(ctx, key, string(jsonData), ttl)
}

func (r *Redis) GetJSON(ctx context.Context, key string, dest interface{}) error {
	data, err := r.Get(ctx, key)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(data), dest)
}
