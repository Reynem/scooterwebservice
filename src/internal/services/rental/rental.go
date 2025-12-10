package rental

import (
	"scooterwebservice/internal/services/rental/interfaces"
)

type ScooterClient interface {
}

type RentalService struct {
	repo    interfaces.TripRepository
	scooter ScooterClient
}
