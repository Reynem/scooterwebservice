package scooter

import "time"

const (
	StatusUnknown   = "unknown"
	StatusAvailable = "available"
	StatusRented    = "rented"
	StatusBroken    = "broken"
)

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
