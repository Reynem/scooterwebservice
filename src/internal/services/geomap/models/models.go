package models

import (
	"context"
	"time"
)

type TripEventType string

const (
	TripReserved TripEventType = "trip.reserved"
	TripStarted  TripEventType = "trip.started"
	TripFinished TripEventType = "trip.finished"
	TripCanceled TripEventType = "trip.canceled"
)

type TripEvent struct {
	Type       TripEventType
	ScooterID  string
	OccurredAt time.Time
}

type RatingEvent struct {
	ScooterID string
}

const (
	StatusUnknown   = "unknown"
	StatusAvailable = "available"
	StatusRented    = "rented"
	StatusBroken    = "broken"
)

type ScooterClient interface {
	GetAllAvailableScooters(ctx context.Context) ([]ScooterInfo, error)
	GetScooter(ctx context.Context, scooterID string) (ScooterInfo, error)
}

type RatingClient interface {
	GetScooterRating(ctx context.Context, scooterID string) (ScooterRating, error)
}

type ScooterInfo struct {
	ID            string
	Name          string
	CurrentCharge int32
	Latitude      float64
	Longitude     float64
	Status        string
	UpdatedAt     time.Time
	Rating        ScooterRating
}

type ScooterRating struct {
	Overall      OverallRating
	Categories   []Category
	TotalRatings int
}

type OverallRating struct {
	Stars int
	Score float64
}

type Category struct {
	Name  string
	Key   string
	Stars int
	Score float64
}

type Cache interface {
	GeoAdd(ctx context.Context, key string, lon, lat float64, member string) error
	GeoRemove(ctx context.Context, key, member string) error
	SetJSON(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	GetJSON(ctx context.Context, key string, dest interface{}) error
	Delete(ctx context.Context, key string) error
	GeoRadius(ctx context.Context, key string, lon, lat, radius float64) ([]string, error)
}
