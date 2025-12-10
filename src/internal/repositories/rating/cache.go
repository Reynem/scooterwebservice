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
	if err := r.cache.Delete(ctx, key); err != nil {
		// TODO: log
	}

	return nil
}

func (r *CacheRatingRepository) GetScooterRating(ctx context.Context, scooterID string) (models.ScooterRating, error) {
	key := r.cacheKey(scooterID)

	if cached, err := r.getFromCache(ctx, key); err == nil {
		return cached, nil
	}

	rating, err := r.repo.GetScooterRating(ctx, scooterID)
	if err != nil {
		return models.ScooterRating{}, err
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		r.saveToCache(ctx, key, rating)
	}()

	return rating, nil
}

// --- helpers ---

func (r *CacheRatingRepository) cacheKey(scooterID string) string {
	return fmt.Sprintf("rating:%s", scooterID)
}

func (r *CacheRatingRepository) getFromCache(ctx context.Context, key string) (models.ScooterRating, error) {
	data, err := r.cache.Get(ctx, key)

	if err != nil {
		return models.ScooterRating{}, err
	}

	var rating models.ScooterRating
	if err := json.Unmarshal([]byte(data), &rating); err != nil {
		return models.ScooterRating{}, fmt.Errorf("cache unmarshal failed: %w", err)
	}

	return rating, nil
}

func (r *CacheRatingRepository) saveToCache(ctx context.Context, key string, rating models.ScooterRating) {
	data, err := json.Marshal(rating)
	if err != nil {
		return
	}

	if err := r.cache.Set(ctx, key, string(data), r.ttl); err != nil {
		// TODO: log
	}
}
