package rating

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"scooterwebservice/internal/services/rating/models"
	"scooterwebservice/pkg/cache"
)

type CacheRatingRepository struct {
	cache *cache.Redis
	repo  models.RatingRepository
	ttl   time.Duration
}

func NewCacheRatingRepository(repo models.RatingRepository, cache *cache.Redis, ttl time.Duration) *CacheRatingRepository {
	return &CacheRatingRepository{
		repo:  repo,
		cache: cache,
		ttl:   ttl,
	}
}

func (r *CacheRatingRepository) SaveRating(ctx context.Context, event models.KafkaEvent) error {
	if err := r.repo.SaveRating(ctx, event); err != nil {
		return err
	}

	key := r.cacheKey(event.ScooterID)
	_ = r.cache.Delete(ctx, key)

	return nil
}

func (r *CacheRatingRepository) GetScooterStats(ctx context.Context, scooterID string) (models.RatingStats, error) {
	key := r.cacheKey(scooterID)

	if cached, err := r.getFromCache(ctx, key); err == nil {
		return cached, nil
	}

	stats, err := r.repo.GetScooterStats(ctx, scooterID)
	if err != nil {
		return models.RatingStats{}, err
	}

	go r.saveAsync(key, stats)

	return stats, nil
}

// --- helpers ---

func (r *CacheRatingRepository) cacheKey(scooterID string) string {
	return fmt.Sprintf("rating:%s", scooterID)
}

func (r *CacheRatingRepository) saveAsync(key string, stats models.RatingStats) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	data, err := json.Marshal(stats)
	if err != nil {
		return
	}

	_ = r.cache.Set(ctx, key, string(data), r.ttl)
}

func (r *CacheRatingRepository) getFromCache(ctx context.Context, key string) (models.RatingStats, error) {
	data, err := r.cache.Get(ctx, key)
	if err != nil {
		return models.RatingStats{}, err
	}

	var stats models.RatingStats
	if err := json.Unmarshal([]byte(data), &stats); err != nil {
		return models.RatingStats{}, err
	}

	return stats, nil
}
