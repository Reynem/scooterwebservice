package models

import (
	"context"
	"errors"
	"time"
)

type TripStatus string

const (
	TripStatusReserved TripStatus = "reserved"
	TripStatusActive   TripStatus = "active"
	TripStatusPaused   TripStatus = "paused"
	TripStatusFinished TripStatus = "finished"
	TripStatusCanceled TripStatus = "canceled"
)

var (
	ErrUserHasActiveTrip   = errors.New("user already has an active trip")
	ErrScooterNotAvailable = errors.New("scooter is not available")
	ErrTripNotFound        = errors.New("trip not found")
	ErrTripExpired         = errors.New("trip reservation expired")
	ErrInvalidTripState    = errors.New("invalid trip state transition")
)

type Trip struct {
	ID             string
	UserID         string
	ScooterID      string
	Status         TripStatus
	ReservedAt     time.Time
	StartedAt      *time.Time
	EndedAt        *time.Time
	ExpiresAt      time.Time
	StartLatitude  float64
	StartLongitude float64
	EndLatitude    *float64
	EndLongitude   *float64
	TotalDistance  float64
	TotalCost      float64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type TripRepository interface {
	Create(ctx context.Context, trip *Trip) error
	Update(ctx context.Context, trip *Trip) error
	GetByID(ctx context.Context, id string) (*Trip, error)
	GetActiveByUser(ctx context.Context, userID string) (*Trip, error)
	GetHistoryByUser(ctx context.Context, userID string, limit, offset int) ([]*Trip, int, error)
	GetReservationsExpiringBefore(ctx context.Context, before time.Time) ([]*Trip, error)
}
