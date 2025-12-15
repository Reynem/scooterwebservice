package rental

import (
	"context"
	"time"

	"scooterwebservice/internal/services/rental/manager"
	"scooterwebservice/internal/services/rental/models"
	"scooterwebservice/internal/transport/kafka/events"
	kafka "scooterwebservice/internal/transport/kafka/rental"

	"github.com/google/uuid"
)

type RentalService struct {
	repo           models.TripRepository
	kafkaProducer  *kafka.KafkaProducer
	manager        *manager.TripManager
	reservationTTL time.Duration
}

func NewRentalService(repo models.TripRepository, kafkaProducer *kafka.KafkaProducer, reservationTTL time.Duration) *RentalService {
	return &RentalService{
		repo:           repo,
		kafkaProducer:  kafkaProducer,
		manager:        manager.NewTripManager(),
		reservationTTL: reservationTTL,
	}
}

func (s *RentalService) ReserveScooter(ctx context.Context, userID, scooterID string) (*models.Trip, error) {
	trip := &models.Trip{
		ID:         uuid.NewString(),
		UserID:     userID,
		ScooterID:  scooterID,
		Status:     models.TripStatusReserved,
		ReservedAt: time.Now(),
		ExpiresAt:  time.Now().Add(s.reservationTTL),
	}

	if err := s.manager.Reserve(userID, scooterID, trip.ID); err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, trip); err != nil {
		s.manager.Release(userID, scooterID)
		return nil, err
	}

	_ = s.kafkaProducer.Publish(ctx, events.TripEvent{
		Type:      events.EventTripReserved,
		TripID:    trip.ID,
		UserID:    userID,
		ScooterID: scooterID,
	})

	return trip, nil
}

func (s *RentalService) StartTrip(ctx context.Context, tripID, userID string, lat, lon float64) (*models.Trip, error) {

	trip, err := s.repo.GetByID(ctx, tripID)
	if err != nil {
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
		Type:      events.EventTripStarted,
		TripID:    trip.ID,
		UserID:    userID,
		ScooterID: trip.ScooterID,
	})

	return trip, nil
}

func (s *RentalService) EndTrip(ctx context.Context, tripID, userID string, lat, lon float64) (*models.Trip, error) {
	trip, err := s.repo.GetByID(ctx, tripID)
	if err != nil {
		return nil, err
	}

	if trip.UserID != userID || trip.Status != models.TripStatusActive {
		return nil, models.ErrInvalidTripState
	}

	now := time.Now()
	trip.Status = models.TripStatusFinished
	trip.EndedAt = &now
	trip.EndLatitude = &lat
	trip.EndLongitude = &lon
	trip.UpdatedAt = now

	if err := s.repo.Update(ctx, trip); err != nil {
		return nil, err
	}

	s.manager.Release(userID, trip.ScooterID)

	_ = s.kafkaProducer.Publish(ctx, events.TripEvent{
		Type:      events.EventTripFinished,
		TripID:    trip.ID,
		UserID:    userID,
		ScooterID: trip.ScooterID,
		Latitude:  lat,
		Longitude: lon,
	})

	return trip, nil
}
