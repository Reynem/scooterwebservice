package rating

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"scooterwebservice/internal/services/rating/interfaces"
	pb "scooterwebservice/pkg/api/proto/rating"
	"scooterwebservice/pkg/cache"
)

type CacheRatingRepository struct {
	cache *cache.Redis
	repo  interfaces.RatingRepository
	ttl   time.Duration
}

func NewCacheRatingRepository(repo interfaces.RatingRepository, cache *cache.Redis, ttl time.Duration) interfaces.RatingRepository {
	return &CacheRatingRepository{
		repo:  repo,
		cache: cache,
		ttl:   ttl,
	}
}

func (r *CacheRatingRepository) AddRating(ctx context.Context, req *pb.AddRatingRequest) error {
	if err := r.repo.AddRating(ctx, req); err != nil {
		return err
	}

	cacheKey := r.ratingKey(req.ScooterId)
	if err := r.cache.Delete(ctx, cacheKey); err != nil {

	}

	return nil
}

func (r *CacheRatingRepository) GetScooterRating(ctx context.Context, scooterID string) (*pb.ScooterRatingResponse, error) {
	cacheKey := r.ratingKey(scooterID)

	if cached, err := r.getFromCache(ctx, cacheKey); err == nil {
		return cached, nil
	}

	rating, err := r.repo.GetScooterRating(ctx, scooterID)
	if err != nil {
		return nil, err
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		r.saveToCache(ctx, cacheKey, rating)
	}()

	return rating, nil
}

func (r *CacheRatingRepository) getFromCache(ctx context.Context, key string) (*pb.ScooterRatingResponse, error) {
	data, err := r.cache.Get(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("cache get failed: %w", err)
	}

	var rating pb.ScooterRatingResponse
	if err := json.Unmarshal([]byte(data), &rating); err != nil {
		return nil, fmt.Errorf("cache unmarshal failed: %w", err)
	}

	return &rating, nil
}

func (r *CacheRatingRepository) saveToCache(ctx context.Context, key string, rating *pb.ScooterRatingResponse) {
	data, err := json.Marshal(rating)
	if err != nil {
		fmt.Printf("cache marshal failed: %v\n", err)
		return
	}

	if err := r.cache.Set(ctx, key, string(data), r.ttl); err != nil {
		fmt.Printf("cache set failed: %v\n", err)
	}
}

func (r *CacheRatingRepository) ratingKey(scooterID string) string {
	return fmt.Sprintf("rating:%s", scooterID)
}

func (r *CacheRatingRepository) InvalidateCache(ctx context.Context, scooterID string) error {
	return r.cache.Delete(ctx, r.ratingKey(scooterID))
}
