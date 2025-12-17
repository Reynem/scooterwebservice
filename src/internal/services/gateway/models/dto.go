package models

import (
	"time"
)

type TripStatus string

const (
	StatusReserved = TripStatus("reserved")
	StatusActive   = TripStatus("active")
	StatusFinished = TripStatus("finished")
	StatusCanceled = TripStatus("canceled")
)

type Trip struct {
	ID             string     `json:"id"`
	UserID         string     `json:"user_id"`
	ScooterID      string     `json:"scooter_id"`
	Status         TripStatus `json:"status"`
	ReservedAt     time.Time  `json:"reserved_at"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	EndedAt        *time.Time `json:"ended_at,omitempty"`
	ExpiresAt      time.Time  `json:"expires_at"`
	StartLatitude  float64    `json:"start_latitude"`
	StartLongitude float64    `json:"start_longitude"`
	EndLatitude    float64    `json:"end_latitude,omitempty"`
	EndLongitude   float64    `json:"end_longitude,omitempty"`
	TotalDistance  float64    `json:"total_distance,omitempty"`
	TotalCost      float64    `json:"total_cost,omitempty"`
}

type ReserveResponse struct {
	TripID     string     `json:"trip_id"`
	Status     TripStatus `json:"status"`
	ReservedAt time.Time  `json:"reserved_at"`
	ExpiresAt  time.Time  `json:"expires_at"`
}

type ReserveRequest struct {
	UserID    string `json:"user_id"`
	ScooterID string `json:"scooter_id"`
}

type StartTripRequest struct {
	TripID    string  `json:"trip_id"`
	UserID    string  `json:"user_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type EndTripRequest struct {
	TripID    string  `json:"trip_id"`
	UserID    string  `json:"user_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type TripHistoryResponse struct {
	Trips []*Trip `json:"trips"`
	Total int32   `json:"total"`
	Page  int32   `json:"page"`
	Limit int32   `json:"limit"`
}

type RadiusRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Radius    float64 `json:"radius"`
}

type RatingCategory struct {
	Name  string  `json:"name"`
	Key   string  `json:"key"`
	Stars int32   `json:"stars"`
	Score float64 `json:"score"`
}

type ScooterRating struct {
	Overall      float64          `json:"overall"`
	TotalRatings int32            `json:"total_ratings"`
	Categories   []RatingCategory `json:"categories"`
}

type User struct {
	ID       string  `json:"id"`
	Nickname string  `json:"nickname"`
	Login    string  `json:"login"`
	Balance  float64 `json:"balance"`
}

type AuthResponse struct {
	ID      string `json:"id"`
	Token   string `json:"jwt_token"`
	Success bool   `json:"success"`
}

type Scooter struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Charge    int32         `json:"current_charge"`
	Latitude  float64       `json:"latitude"`
	Longitude float64       `json:"longitude"`
	Status    string        `json:"status"`
	UpdatedAt int64         `json:"updated_at"`
	Rating    ScooterRating `json:"rating"`
}

type GeoMapResponse struct {
	Scooters []Scooter `json:"scooters"`
}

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
