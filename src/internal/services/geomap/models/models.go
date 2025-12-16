package models

import (
	"context"
	"time"
)

const (
	StatusUnknown   = "unknown"
	StatusAvailable = "available"
	StatusRented    = "rented"
	StatusBroken    = "broken"
)

type ScooterClient interface {
	GetAllAvailableScooters(ctx context.Context) ([]ScooterInfo, error)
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
