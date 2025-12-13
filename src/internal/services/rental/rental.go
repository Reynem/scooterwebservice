package rental

import (
	"scooterwebservice/internal/services/rental/models"
)

type ScooterClient interface {
}

type RentalService struct {
	repo    models.TripRepository
	scooter ScooterClient
}
