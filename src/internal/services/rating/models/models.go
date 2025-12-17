package models

import (
	"context"
	"time"
)

type RateEvent struct {
	ScooterID string    `json:"scooter_id"`
	UserID    string    `json:"user_id"`
	Clean     int       `json:"clean"`
	Control   int       `json:"control"`
	Speed     int       `json:"speed"`
	Brakes    int       `json:"brakes"`
	TripID    string    `json:"trip_id"`
	Timestamp time.Time `json:"timestamp"`
}

type RatingStats struct {
	TotalRatings int
	AvgClean     float64
	AvgControl   float64
	AvgSpeed     float64
	AvgBrakes    float64
	AvgOverall   float64
}

type ScooterRating struct {
	ScooterID    string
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

type RatingRepository interface {
	SaveRating(ctx context.Context, event RateEvent) error
	GetScooterStats(ctx context.Context, scooterID string) (RatingStats, error)
}
