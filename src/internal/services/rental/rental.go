package rental

import (
	"context"
	"errors"
	"math"
	"time"

	"scooterwebservice/internal/services/rental/models"
	"scooterwebservice/internal/transport/kafka/events"
	kafka "scooterwebservice/internal/transport/kafka/rental"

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
	if err := validateIDs(userID, scooterID); err != nil {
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

	if err := s.repo.CreateAtomic(ctx, trip); err != nil {
		return nil, err
	}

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
	if err := validateIDs(tripID, userID); err != nil {
		return nil, err
	}

	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return nil, errors.New("invalid coordinates for trip start")
	}

	trip, err := s.repo.GetByID(ctx, tripID)
	if err != nil {
		if errors.Is(err, models.ErrTripNotFound) {
			return nil, models.ErrTripNotFound
		}
		return nil, err
	}

	if trip.UserID != userID || trip.Status != models.TripStatusReserved {
		return nil, models.ErrInvalidTripState
	}

	now := time.Now()
	trip.Status = models.TripStatusActive
	trip.StartedAt = &now
	trip.StartLatitude = lat
	trip.StartLongitude = lon
	trip.UpdatedAt = now

	if err := s.repo.Update(ctx, trip); err != nil {
		return nil, err
	}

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
	if err := validateIDs(tripID, userID); err != nil {
		return nil, err
	}

	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return nil, errors.New("invalid coordinates for trip end")
	}

	trip, err := s.repo.GetByID(ctx, tripID)
	if err != nil {
		if errors.Is(err, models.ErrTripNotFound) {
			return nil, models.ErrTripNotFound
		}
		return nil, err
	}

	if trip.UserID != userID || trip.Status != models.TripStatusActive {
		return nil, models.ErrInvalidTripState
	}

	now := time.Now()

	if trip.StartedAt == nil {
		return nil, models.ErrMissingStartTime
	}

	durationMin := now.Sub(*trip.StartedAt).Minutes()
	distanceKm := calculateHaversineDistance(trip.StartLatitude, trip.StartLongitude, lat, lon)

	trip.Status = models.TripStatusFinished
	trip.EndedAt = &now
	trip.EndLatitude = &lat
	trip.EndLongitude = &lon

	trip.TotalDistance = distanceKm
	trip.TotalCost = s.PriceBaseUnlock + (durationMin * s.PricePerMinute)

	trip.TotalCost = math.Round(trip.TotalCost*100) / 100

	trip.UpdatedAt = now

	if err := s.repo.Update(ctx, trip); err != nil {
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
	if err := validateIDs(tripID, userID); err != nil {
		return err
	}

	trip, err := s.repo.GetByID(ctx, tripID)
	if err != nil {
		if errors.Is(err, models.ErrTripNotFound) {
			return models.ErrTripNotFound
		}
		return err
	}

	if trip.UserID != userID || trip.Status != models.TripStatusReserved {
		return models.ErrInvalidTripState
	}

	now := time.Now()
	trip.Status = models.TripStatusCanceled
	trip.EndedAt = &now
	trip.UpdatedAt = now

	if err := s.repo.Update(ctx, trip); err != nil {
		return err
	}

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
	if err := validateIDs(userID); err != nil {
		return nil, err
	}

	return s.repo.GetActiveByUser(ctx, userID)
}

func (s *RentalService) GetTripHistory(ctx context.Context, userID string, limit, offset int) ([]*models.Trip, int, error) {
	if err := validateIDs(userID); err != nil {
		return nil, 0, err
	}

	if limit <= 0 || limit > 100 {
		return nil, 0, errors.New("limit must be between 1 and 100")
	}

	if offset < 0 {
		return nil, 0, errors.New("offset cannot be negative")
	}

	return s.repo.GetHistoryByUser(ctx, userID, limit, offset)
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
