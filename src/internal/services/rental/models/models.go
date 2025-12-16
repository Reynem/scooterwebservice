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
	TripStatusFinished TripStatus = "finished"
	TripStatusCanceled TripStatus = "canceled"
)

var (
	ErrUserHasActiveTrip   = errors.New("user already has an active trip")
	ErrScooterNotAvailable = errors.New("scooter is not available")
	ErrTripNotFound        = errors.New("trip not found")
	ErrTripExpired         = errors.New("trip reservation expired")
	ErrInvalidTripState    = errors.New("invalid trip state transition")
	ErrEmptyFields         = errors.New("id or scooter id are empty")
	ErrMissingStartTime    = errors.New("start time os empty")
)

type Trip struct {
	ID             string
	UserID         string
	ScooterID      string
	Status         TripStatus
	ReservedAt     time.Time
	StartedAt      *time.Time // может быть NULL в бд
	EndedAt        *time.Time // может быть NULL в бд
	ExpiresAt      time.Time
	StartLatitude  float64
	StartLongitude float64
	EndLatitude    *float64 // может быть NULL в бд
	EndLongitude   *float64 // может быть NULL в бд
	TotalDistance  float64
	TotalCost      float64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
type TripRepository interface {
	CreateAtomic(ctx context.Context, trip *Trip) error
	Update(ctx context.Context, trip *Trip) error
	GetByID(ctx context.Context, id string) (*Trip, error)
	GetActiveByUser(ctx context.Context, userID string) (*Trip, error)
	GetHistoryByUser(ctx context.Context, userID string, limit, offset int) ([]*Trip, int, error)
}
