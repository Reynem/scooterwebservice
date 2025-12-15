package geomap

import (
	"context"
	"fmt"
	"scooterwebservice/internal/services/geomap/models"
	"scooterwebservice/pkg/cache"
	"time"
)

const (
	geoKey             = "scooters_geo"
	scooterCachePrefix = "scooter_info:"
	cacheTTL           = 10 * time.Minute
)

type GeoMapService struct {
	scooter models.ScooterClient
	rating  models.RatingClient
	cache   *cache.Redis
}

func NewGeoMapService(scooter models.ScooterClient, rating models.RatingClient, cache *cache.Redis) (*GeoMapService, error) {
	service := &GeoMapService{
		scooter: scooter,
		rating:  rating,
		cache:   cache,
	}

	if err := service.initCache(context.Background()); err != nil {
		return nil, err
	}

	return service, nil
}

func (s *GeoMapService) initCache(ctx context.Context) error {
	scooters, err := s.scooter.GetAllAvailableScooters(ctx)
	if err != nil {
		return fmt.Errorf("get scooters: %w", err)
	}

	for _, sc := range scooters {
		rating, err := s.rating.GetScooterRating(ctx, sc.ID)
		if err != nil {
			return fmt.Errorf("get rating: %w", err)
		}

		sc.Rating = rating
		sc.UpdatedAt = time.Now()

		if err := s.saveScooter(ctx, sc); err != nil {
			return err
		}
	}

	return nil
}

func (s *GeoMapService) UpdateStatusEvent(ctx context.Context, scooterID string, status string) error {
	key := scooterCachePrefix + scooterID

	var sc models.ScooterInfo
	if err := s.cache.GetJSON(ctx, key, &sc); err != nil {
		return err
	}

	sc.Status = status
	sc.UpdatedAt = time.Now()

	return s.saveScooter(ctx, sc)
}

func (s *GeoMapService) UpdateLocationEvent(ctx context.Context, scooterID string, lat, lon float64) error {
	key := scooterCachePrefix + scooterID

	var sc models.ScooterInfo
	if err := s.cache.GetJSON(ctx, key, &sc); err != nil {
		return err
	}

	sc.Latitude = lat
	sc.Longitude = lon
	sc.UpdatedAt = time.Now()

	return s.saveScooter(ctx, sc)
}

func (s *GeoMapService) GetAllAvailableInRadius(ctx context.Context, lat, lon, radius float64) ([]models.ScooterInfo, error) {
	ids, err := s.cache.GeoRadius(ctx, geoKey, lon, lat, radius)
	if err != nil {
		return nil, err
	}

	result := make([]models.ScooterInfo, 0, len(ids))

	for _, id := range ids {
		var sc models.ScooterInfo
		if err := s.cache.GetJSON(ctx, scooterCachePrefix+id, &sc); err != nil {
			continue
		}
		result = append(result, sc)
	}

	return result, nil
}

func (s *GeoMapService) saveScooter(ctx context.Context, sc models.ScooterInfo) error {
	key := scooterCachePrefix + sc.ID

	if sc.Status == models.StatusAvailable {
		if err := s.cache.GeoAdd(
			ctx,
			geoKey,
			sc.Longitude,
			sc.Latitude,
			sc.ID,
		); err != nil {
			return err
		}
	} else {
		_ = s.cache.GeoRemove(ctx, geoKey, sc.ID)
	}

	return s.cache.SetJSON(ctx, key, sc, cacheTTL)
}
