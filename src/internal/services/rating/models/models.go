package models

import (
	"context"
	"time"
)

type KafkaEvent struct {
	ScooterID string
	UserID    string
	Clean     int
	Control   int
	Speed     int
	Brakes    int
	TripID    string
	Timestamp time.Time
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
	SaveRating(ctx context.Context, event KafkaEvent) error
	GetScooterStats(ctx context.Context, scooterID string) (RatingStats, error)
}
