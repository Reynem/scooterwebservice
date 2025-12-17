package rental

import (
	"context"
	"errors"
	"math"
	"time"

	"scooterwebservice/internal/services/rental/models"
	"scooterwebservice/internal/transport/kafka/events"
	kafka "scooterwebservice/internal/transport/kafka/rental"
	"scooterwebservice/pkg/logger"

	"github.com/google/uuid"
)

const (
	EarthRadiusKm = 6371.0
)

type RentalService struct {
	repo            models.TripRepository
	kafkaProducer   kafka.RentalProducer
	reservationTTL  time.Duration
	PricePerMinute  float64
	PriceBaseUnlock float64
}

func NewRentalService(repo models.TripRepository, kafkaProducer kafka.RentalProducer, reservationTTL time.Duration, pricePerMinute, priceBaseUnlock float64) *RentalService {
	return &RentalService{
		repo:            repo,
		kafkaProducer:   kafkaProducer,
		reservationTTL:  reservationTTL,
		PricePerMinute:  pricePerMinute,
		PriceBaseUnlock: priceBaseUnlock,
	}
}

func (s *RentalService) ReserveScooter(ctx context.Context, userID, scooterID string) (*models.Trip, error) {
	lg := logger.LoggerFromContext(ctx)

	if err := validateIDs(userID, scooterID); err != nil {
		lg.Error(ctx, "Validation failed for reservation", logger.ErrorField(err))
		return nil, err
	}

	trip := &models.Trip{
		ID:         uuid.NewString(),
		UserID:     userID,
		ScooterID:  scooterID,
		Status:     models.TripStatusReserved,
		ReservedAt: time.Now(),
		ExpiresAt:  time.Now().Add(s.reservationTTL),
	}

	lg.Info(ctx, "Creating atomic reservation in repo",
		logger.StringField("trip_id", trip.ID),
		logger.StringField("scooter_id", scooterID))

	if err := s.repo.CreateAtomic(ctx, trip); err != nil {
		lg.Error(ctx, "Failed to create reservation in DB", logger.ErrorField(err))
		return nil, err
	}

	lg.Info(ctx, "Publishing reservation event to Kafka", logger.StringField("trip_id", trip.ID))
	_ = s.kafkaProducer.Publish(ctx, events.TripEvent{
		Type:       events.EventTripReserved,
		TripID:     trip.ID,
		UserID:     userID,
		ScooterID:  scooterID,
		OccurredAt: time.Now(),
	})

	return trip, nil
}
func (s *RentalService) StartTrip(ctx context.Context, tripID, userID string, lat, lon float64) (*models.Trip, error) {
	lg := logger.LoggerFromContext(ctx)

	if err := validateIDs(tripID, userID); err != nil {
		return nil, err
	}

	lg.Info(ctx, "Attempting to start trip",
		logger.StringField("trip_id", tripID),
		logger.Float64Field("lat", lat),
		logger.Float64Field("lon", lon))

	trip, err := s.repo.GetByID(ctx, tripID)
	if err != nil {
		lg.Error(ctx, "Failed to find trip for start", logger.ErrorField(err))
		return nil, err
	}

	if trip.UserID != userID || trip.Status != models.TripStatusReserved {
		lg.Error(ctx, "Trip state invalid for start",
			logger.StringField("current_status", string(trip.Status)),
			logger.StringField("expected_user", trip.UserID))
		return nil, models.ErrInvalidTripState
	}

	now := time.Now()
	trip.Status = models.TripStatusActive
	trip.StartedAt = &now
	trip.StartLatitude = lat
	trip.StartLongitude = lon
	trip.UpdatedAt = now

	if err := s.repo.Update(ctx, trip); err != nil {
		lg.Error(ctx, "Failed to update trip status to active", logger.ErrorField(err))
		return nil, err
	}

	lg.Info(ctx, "Trip started successfully", logger.StringField("trip_id", trip.ID))
	_ = s.kafkaProducer.Publish(ctx, events.TripEvent{
		Type:       events.EventTripStarted,
		TripID:     trip.ID,
		UserID:     userID,
		ScooterID:  trip.ScooterID,
		Latitude:   lat,
		Longitude:  lon,
		OccurredAt: now,
	})

	return trip, nil
}

func (s *RentalService) EndTrip(ctx context.Context, tripID, userID string, lat, lon float64) (*models.Trip, error) {
	lg := logger.LoggerFromContext(ctx)

	lg.Info(ctx, "Attempting to end trip", logger.StringField("trip_id", tripID))

	trip, err := s.repo.GetByID(ctx, tripID)
	if err != nil {
		lg.Error(ctx, "Failed to find trip for end", logger.ErrorField(err))
		return nil, err
	}

	if trip.UserID != userID || trip.Status != models.TripStatusActive {
		return nil, models.ErrInvalidTripState
	}

	now := time.Now()
	if trip.StartedAt == nil {
		lg.Error(ctx, "Trip has no start time record", logger.StringField("trip_id", tripID))
		return nil, models.ErrMissingStartTime
	}

	durationMin := now.Sub(*trip.StartedAt).Minutes()
	distanceKm := calculateHaversineDistance(trip.StartLatitude, trip.StartLongitude, lat, lon)

	trip.Status = models.TripStatusFinished
	trip.EndedAt = &now
	trip.EndLatitude = &lat
	trip.EndLongitude = &lon
	trip.TotalDistance = distanceKm
	trip.TotalCost = math.Round((s.PriceBaseUnlock+(durationMin*s.PricePerMinute))*100) / 100
	trip.UpdatedAt = now

	lg.Info(ctx, "Calculated trip results",
		logger.Float64Field("duration_min", durationMin),
		logger.Float64Field("cost", trip.TotalCost),
		logger.Float64Field("dist_km", distanceKm))

	if err := s.repo.Update(ctx, trip); err != nil {
		lg.Error(ctx, "Failed to save finished trip to DB", logger.ErrorField(err))
		return nil, err
	}

	_ = s.kafkaProducer.Publish(ctx, events.TripEvent{
		Type:       events.EventTripFinished,
		TripID:     trip.ID,
		UserID:     userID,
		ScooterID:  trip.ScooterID,
		Latitude:   lat,
		Longitude:  lon,
		OccurredAt: now,
		TotalPrice: trip.TotalCost,
		Distance:   trip.TotalDistance,
	})

	return trip, nil
}

func (s *RentalService) CancelReservation(ctx context.Context, tripID, userID string) error {
	lg := logger.LoggerFromContext(ctx)

	lg.Info(ctx, "Attempting to cancel reservation",
		logger.StringField("trip_id", tripID),
		logger.StringField("user_id", userID))

	if err := validateIDs(tripID, userID); err != nil {
		return err
	}

	trip, err := s.repo.GetByID(ctx, tripID)
	if err != nil {
		if errors.Is(err, models.ErrTripNotFound) {
			lg.Error(ctx, "CancelReservation: trip not found", logger.StringField("trip_id", tripID))
			return models.ErrTripNotFound
		}
		lg.Error(ctx, "CancelReservation: repo error", logger.ErrorField(err))
		return err
	}

	if trip.UserID != userID || trip.Status != models.TripStatusReserved {
		lg.Error(ctx, "CancelReservation: invalid state for cancellation",
			logger.StringField("actual_user", trip.UserID),
			logger.StringField("status", string(trip.Status)))
		return models.ErrInvalidTripState
	}

	now := time.Now()
	trip.Status = models.TripStatusCanceled
	trip.EndedAt = &now
	trip.UpdatedAt = now

	if err := s.repo.Update(ctx, trip); err != nil {
		lg.Error(ctx, "CancelReservation: failed to update DB", logger.ErrorField(err))
		return err
	}

	lg.Info(ctx, "Reservation canceled successfully, notifying via Kafka", logger.StringField("trip_id", trip.ID))
	_ = s.kafkaProducer.Publish(ctx, events.TripEvent{
		Type:       events.EventTripCanceled,
		TripID:     trip.ID,
		UserID:     userID,
		ScooterID:  trip.ScooterID,
		OccurredAt: now,
	})

	return nil
}

func (s *RentalService) GetActiveTrip(ctx context.Context, userID string) (*models.Trip, error) {
	lg := logger.LoggerFromContext(ctx)

	lg.Debug(ctx, "Service: checking active trip", logger.StringField("user_id", userID))

	if err := validateIDs(userID); err != nil {
		return nil, err
	}

	trip, err := s.repo.GetActiveByUser(ctx, userID)
	if err != nil {
		if errors.Is(err, models.ErrTripNotFound) {
			lg.Debug(ctx, "No active trip for user", logger.StringField("user_id", userID))
			return nil, models.ErrTripNotFound
		}
		lg.Error(ctx, "GetActiveTrip: repo error", logger.ErrorField(err))
		return nil, err
	}

	lg.Info(ctx, "Active trip found",
		logger.StringField("user_id", userID),
		logger.StringField("trip_id", trip.ID))

	return trip, nil
}

func (s *RentalService) GetTripHistory(ctx context.Context, userID string, limit, offset int) ([]*models.Trip, int, error) {
	lg := logger.LoggerFromContext(ctx)

	lg.Info(ctx, "Fetching history from repo",
		logger.StringField("user_id", userID),
		logger.Int32Field("offset", int32(offset)),
		logger.Int32Field("limit", int32(limit)))

	trips, total, err := s.repo.GetHistoryByUser(ctx, userID, limit, offset)
	if err != nil {
		lg.Error(ctx, "Repo GetHistoryByUser error", logger.ErrorField(err))
		return nil, 0, err
	}

	lg.Info(ctx, "History results",
		logger.Int32Field("returned", int32(len(trips))),
		logger.Int32Field("total_available", int32(total)))

	return trips, total, nil
}

// --- Helpers ---

// calculateHaversineDistance использует формулу гаверсинуса для расчета расстояния между двумя координатами
func calculateHaversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	dLat := (lat2 - lat1) * (math.Pi / 180.0)
	dLon := (lon2 - lon1) * (math.Pi / 180.0)

	lat1Rad := lat1 * (math.Pi / 180.0)
	lat2Rad := lat2 * (math.Pi / 180.0)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Sin(dLon/2)*math.Sin(dLon/2)*math.Cos(lat1Rad)*math.Cos(lat2Rad)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return EarthRadiusKm * c
}

func validateIDs(ids ...string) error {
	for _, id := range ids {
		if id == "" {
			return models.ErrEmptyFields
		}
	}
	return nil
}
