package models

import (
	"context"
)

type GeoMapGateway interface {
	GetScootersInRadius(ctx context.Context, lat float64, lon float64, rad float64) ([]Scooter, error)
}

type RentalGateway interface {
	Reserve(ctx context.Context, userID, scooterID string) (*ReserveResponse, error)
	CancelReserve(ctx context.Context, tripID, userID string) error
	Start(ctx context.Context, tripID, userID string, lat, lon float64) (*Trip, error)
	End(ctx context.Context, tripID, userID string, lat, lon float64) (*Trip, error)
	GetActive(ctx context.Context, userID string) (*Trip, error)
	GetHistory(ctx context.Context, userID string, page int32, limit int32) ([]*Trip, int32, error)
}

type UserGateway interface {
	Register(ctx context.Context, nickname, login, password string) (*AuthResponse, error)
	Login(ctx context.Context, login, password string) (*AuthResponse, error)
	GetUser(ctx context.Context, userID string) (*User, error)
	UpdateBalance(ctx context.Context, userID string, amount float64, reason string) (float64, error)
	ValidateToken(ctx context.Context, token string) (string, bool, error)
}

type RatingProducer interface {
	SendRating(ctx context.Context, event RateEvent) error
}
