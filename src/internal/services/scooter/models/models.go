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

type ScooterRepository interface {
	Create(ctx context.Context, scooter *Scooter) error
	Get(ctx context.Context, id string) (*Scooter, error)
	GetAllAvailable(ctx context.Context) ([]*Scooter, error)
	Update(ctx context.Context, scooter *Scooter) error
	Delete(ctx context.Context, id string) error
	UpdateStatus(ctx context.Context, id, status string) error
	UpdateLocation(ctx context.Context, id string, latitude, longitude float64) error
}

type Scooter struct {
	ID            string    `db:"id"`
	Name          string    `db:"name"`
	CurrentCharge int32     `db:"current_charge"`
	Latitude      float64   `db:"latitude"`
	Longitude     float64   `db:"longitude"`
	Status        string    `db:"status"`
	CreatedAt     time.Time `db:"created_at"`
	UpdatedAt     time.Time `db:"updated_at"`
}
