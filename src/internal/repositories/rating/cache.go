package rating

import (
	"context"
	"fmt"
	"time"

	"scooterwebservice/internal/services/rating/models"
	"scooterwebservice/pkg/cache"
)

type CacheRatingRepository struct {
	cache *cache.Redis
	repo  models.RatingRepository
}

func NewCacheRatingRepository(repo models.RatingRepository, cache *cache.Redis) *CacheRatingRepository {
	return &CacheRatingRepository{
		repo:  repo,
		cache: cache,
	}
}

func (c *CacheRatingRepository) Close() error {
	return c.cache.Close()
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

	var stats models.RatingStats
	if err := r.cache.GetJSON(ctx, key, &stats); err == nil {
		return stats, nil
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

	_ = r.cache.SetJSON(ctx, key, stats, r.cache.Config.TTL)
}
