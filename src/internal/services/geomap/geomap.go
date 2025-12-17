package geomap

import (
	"context"
	"fmt"
	"scooterwebservice/internal/services/geomap/models"
	"scooterwebservice/pkg/logger"
	"time"
)

const (
	geoKey             = "scooters_geo"
	scooterCachePrefix = "scooter_info:"
)

type GeoMapService struct {
	scooter  models.ScooterClient
	rating   models.RatingClient
	cache    models.Cache
	cacheTTL time.Duration
}

func NewGeoMapService(scooter models.ScooterClient, rating models.RatingClient, cache models.Cache, ttl time.Duration, skipInit bool) (*GeoMapService, error) {
	service := &GeoMapService{
		scooter:  scooter,
		rating:   rating,
		cache:    cache,
		cacheTTL: ttl,
	}

	if skipInit == false {
		if err := service.initCache(context.Background()); err != nil {
			return nil, err
		}
	}

	return service, nil
}

func (s *GeoMapService) initCache(ctx context.Context) error {
	lg := logger.LoggerFromContext(ctx)

	lg.Info(ctx, "Init Geomap")

	scooters, err := s.scooter.GetAllAvailableScooters(ctx)
	if err != nil {
		return err
	}

	for _, sc := range scooters {
		lg.Info(ctx, "Getting Scooter rating: ", logger.StringField("scooter_id", sc.ID))

		rating, err := s.rating.GetScooterRating(ctx, sc.ID)
		if err != nil {
			return err
		}

		sc.Rating = rating
		sc.Status = models.StatusAvailable
		sc.UpdatedAt = time.Now()

		if err := s.saveScooter(ctx, sc); err != nil {
			return err
		}
	}

	return nil
}

func (s *GeoMapService) HandleTripEvent(ctx context.Context, e models.TripEvent) error {
	lg := logger.LoggerFromContext(ctx)

	lg.Info(ctx, "Handling Trip Event")
	switch e.Type {
	case models.TripReserved, models.TripStarted:
		return s.removeScooter(ctx, e.ScooterID)

	case models.TripFinished, models.TripCanceled:
		return s.addScooterFromService(ctx, e.ScooterID)
	}

	return nil
}

func (s *GeoMapService) HandleRatingEvent(ctx context.Context, e models.RatingEvent) error {
	lg := logger.LoggerFromContext(ctx)

	lg.Info(ctx, "Handling Rating Event")

	rating, err := s.rating.GetScooterRating(ctx, e.ScooterID)
	if err != nil {
		return err
	}

	key := scooterCachePrefix + e.ScooterID

	var sc models.ScooterInfo
	if err := s.cache.GetJSON(ctx, key, &sc); err != nil {
		return nil
	}

	sc.Rating = rating
	sc.UpdatedAt = time.Now()

	return s.cache.SetJSON(ctx, key, sc, s.cacheTTL)
}

func (s *GeoMapService) GetAllAvailableInRadius(ctx context.Context, lat, lon, radius float64) ([]models.ScooterInfo, error) {
	lg := logger.LoggerFromContext(ctx)

	lg.Info(ctx, "Handling AllAvailableInRadius")

	if radius <= 0 {
		return nil, fmt.Errorf("radius must be positive")
	}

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

	return s.cache.SetJSON(ctx, key, sc, s.cacheTTL)
}

func (s *GeoMapService) removeScooter(ctx context.Context, scooterID string) error {
	_ = s.cache.GeoRemove(ctx, geoKey, scooterID)
	_ = s.cache.Delete(ctx, scooterCachePrefix+scooterID)
	return nil
}

func (s *GeoMapService) addScooterFromService(ctx context.Context, scooterID string) error {
	lg := logger.LoggerFromContext(ctx)

	lg.Info(ctx, "addScooterFromService", logger.StringField("msg", "requesting scooter"), logger.StringField("scooter_id", scooterID))
	sc, err := s.scooter.GetScooter(ctx, scooterID)
	if err != nil {
		return err
	}

	lg.Info(ctx, "addScooterFromService", logger.StringField("msg", "requesting scooter rating"), logger.StringField("scooter_id", sc.ID))
	rating, err := s.rating.GetScooterRating(ctx, scooterID)
	if err != nil {
		return err
	}

	sc.Rating = rating
	sc.UpdatedAt = time.Now()

	return s.saveScooter(ctx, sc)
}
