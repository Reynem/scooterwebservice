package rental

import "scooterwebservice/internal/services/rental/interfaces"

type RentalService struct {
	repo interfaces.TripRepository
}
