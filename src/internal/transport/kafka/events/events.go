package events

import "time"

const (
	StatusUnknown   = "unknown"
	StatusAvailable = "available"
	StatusRented    = "rented"
	StatusBroken    = "broken"
)

type EventType string

const EventTripRated = "trip.rated"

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

const (
	EventTripReserved EventType = "trip.reserved"
	EventTripStarted  EventType = "trip.started"
	EventTripFinished EventType = "trip.finished"
	EventTripCanceled EventType = "trip.canceled"
)

type TripEvent struct {
	Type      EventType `json:"type"`
	TripID    string    `json:"trip_id"`
	UserID    string    `json:"user_id"`
	ScooterID string    `json:"scooter_id"`

	Latitude  float64 `json:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty"`

	OccurredAt time.Time `json:"occurred_at"`

	TotalPrice float64 `json:"total_price,omitempty"`
	Distance   float64 `json:"distance,omitempty"`
}
