package rating

import (
	"context"
	"fmt"
	"scooterwebservice/internal/services/rating/models"
)

var (
	ErrInvalidRating   = fmt.Errorf("rating values must be between 1 and 5")
	ErrScooterNotFound = fmt.Errorf("scooter not found")
	ErrMissingFields   = fmt.Errorf("scooter_id and user_id are required")
	ErrScooterID       = fmt.Errorf("scooter_id is required")
)

type RatingService struct {
	repo models.RatingRepository
}

func NewRatingService(repo models.RatingRepository) *RatingService {
	return &RatingService{
		repo: repo,
	}
}

func (s *RatingService) AddRating(ctx context.Context) error {

}

func (s *RatingService) GetScooterRating(ctx context.Context) (*models.RatingRepository, error) {

}
