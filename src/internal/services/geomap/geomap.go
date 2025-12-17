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

func NewGeoMapService(ctx context.Context, scooter models.ScooterClient, rating models.RatingClient, cache models.Cache, ttl time.Duration, skipInit bool) (*GeoMapService, error) {
	service := &GeoMapService{
		scooter:  scooter,
		rating:   rating,
		cache:    cache,
		cacheTTL: ttl,
	}

	if skipInit == false {
		if err := service.initCache(ctx); err != nil {
			return nil, err
		}
	}

	return service, nil
}

func (s *GeoMapService) initCache(ctx context.Context) error {
	lg := logger.LoggerFromContext(ctx)
	lg.Info(ctx, "Starting Geomap cache initialization")

	scooters, err := s.scooter.GetAllAvailableScooters(ctx)
	if err != nil {
		lg.Error(ctx, "Failed to fetch scooters for cache init", logger.ErrorField(err))
		return err
	}

	lg.Info(ctx, "Fetched available scooters", logger.IntField("count", len(scooters)))

	for _, sc := range scooters {
		rating, err := s.rating.GetScooterRating(ctx, sc.ID)
		if err != nil {
			lg.Info(ctx, "Could not get rating for scooter during init, skipping",
				logger.StringField("scooter_id", sc.ID),
				logger.ErrorField(err))
			continue
		}

		sc.Rating = rating
		sc.Status = models.StatusAvailable
		sc.UpdatedAt = time.Now()

		if err := s.saveScooter(ctx, sc); err != nil {
			lg.Error(ctx, "Failed to save scooter to cache during init",
				logger.StringField("scooter_id", sc.ID),
				logger.ErrorField(err))
			return err
		}
	}

	lg.Info(ctx, "Geomap cache initialization completed successfully")
	return nil
}

func (s *GeoMapService) HandleTripEvent(ctx context.Context, e models.TripEvent) error {
	lg := logger.LoggerFromContext(ctx)

	lg.Info(ctx, "Processing Trip Event",
		logger.StringField("event_type", string(e.Type)),
		logger.StringField("scooter_id", e.ScooterID))

	switch e.Type {
	case models.TripReserved, models.TripStarted:
		if err := s.removeScooter(ctx, e.ScooterID); err != nil {
			lg.Error(ctx, "Failed to remove scooter from map on reservation/start",
				logger.StringField("scooter_id", e.ScooterID), logger.ErrorField(err))
			return err
		}
		lg.Info(ctx, "Scooter removed from map", logger.StringField("scooter_id", e.ScooterID))

	case models.TripFinished, models.TripCanceled:
		if err := s.addScooterFromService(ctx, e.ScooterID); err != nil {
			lg.Error(ctx, "Failed to add scooter back to map",
				logger.StringField("scooter_id", e.ScooterID), logger.ErrorField(err))
			return err
		}
		lg.Info(ctx, "Scooter added back to map", logger.StringField("scooter_id", e.ScooterID))
	}

	return nil
}

func (s *GeoMapService) HandleRatingEvent(ctx context.Context, e models.RatingEvent) error {
	lg := logger.LoggerFromContext(ctx)

	lg.Info(ctx, "Processing Rating Event",
		logger.StringField("scooter_id", e.ScooterID))

	rating, err := s.rating.GetScooterRating(ctx, e.ScooterID)
	if err != nil {
		lg.Error(ctx, "Failed to fetch updated rating from service",
			logger.StringField("scooter_id", e.ScooterID), logger.ErrorField(err))
		return err
	}

	key := scooterCachePrefix + e.ScooterID
	var sc models.ScooterInfo
	if err := s.cache.GetJSON(ctx, key, &sc); err != nil {
		lg.Info(ctx, "Scooter not found in cache for rating update",
			logger.StringField("scooter_id", e.ScooterID))
		return nil
	}

	sc.Rating = rating
	sc.UpdatedAt = time.Now()

	if err := s.cache.SetJSON(ctx, key, sc, s.cacheTTL); err != nil {
		lg.Error(ctx, "Failed to update scooter rating in cache",
			logger.StringField("scooter_id", e.ScooterID), logger.ErrorField(err))
		return err
	}

	lg.Debug(ctx, "Scooter rating updated in cache", logger.StringField("scooter_id", e.ScooterID))
	return nil
}

func (s *GeoMapService) GetAllAvailableInRadius(ctx context.Context, lat, lon, radius float64) ([]models.ScooterInfo, error) {
	lg := logger.LoggerFromContext(ctx)

	lg.Info(ctx, "Searching scooters in radius",
		logger.Float64Field("lat", lat),
		logger.Float64Field("lon", lon),
		logger.Float64Field("radius_m", radius))

	if radius <= 0 {
		return nil, fmt.Errorf("radius must be positive")
	}

	ids, err := s.cache.GeoRadius(ctx, geoKey, lon, lat, radius)
	if err != nil {
		lg.Error(ctx, "Redis GeoRadius operation failed", logger.ErrorField(err))
		return nil, err
	}

	lg.Debug(ctx, "Found scooters in radius", logger.IntField("ids_count", len(ids)))

	result := make([]models.ScooterInfo, 0, len(ids))
	for _, id := range ids {
		var sc models.ScooterInfo
		if err := s.cache.GetJSON(ctx, scooterCachePrefix+id, &sc); err != nil {
			lg.Info(ctx, "Failed to get scooter details from cache", logger.StringField("scooter_id", id))
			continue
		}
		result = append(result, sc)
	}

	lg.Info(ctx, "Radius search completed", logger.IntField("result_count", len(result)))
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
