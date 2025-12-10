package rating

import (
	"context"
	"fmt"
	"scooterwebservice/internal/services/rating/models"
)

var (
	ErrInvalidRating = fmt.Errorf("rating values must be between 1 and 5")
	ErrMissingFields = fmt.Errorf("scooter_id and user_id are required")
	ErrScooterID     = fmt.Errorf("scooter_id is required")
)

type RatingService struct {
	repo models.RatingRepository
}

func NewRatingService(repo models.RatingRepository) *RatingService {
	return &RatingService{
		repo: repo,
	}
}

func (s *RatingService) ProcessEvent(ctx context.Context, event models.KafkaEvent) error {
	if err := validateEvent(event); err != nil {
		return fmt.Errorf("invalid rating event: %w", err)
	}

	if err := s.repo.SaveRating(ctx, event); err != nil {
		return fmt.Errorf("failed to save rating: %w", err)
	}

	return nil
}

func (s *RatingService) GetScooterRating(ctx context.Context, scooterID string) (models.ScooterRating, error) {
	if scooterID == "" {
		return models.ScooterRating{}, ErrScooterID
	}

	rating, err := s.repo.GetScooterRating(ctx, scooterID)
	if err != nil {
		return models.ScooterRating{}, fmt.Errorf("failed to get scooter rating: %w", err)
	}

	return rating, nil
}

func validateEvent(event models.KafkaEvent) error {
	if event.ScooterID == "" || event.UserID == "" {
		return ErrMissingFields
	}

	if event.Clean < 1 || event.Clean > 5 ||
		event.Control < 1 || event.Control > 5 ||
		event.Speed < 1 || event.Speed > 5 ||
		event.Brakes < 1 || event.Brakes > 5 {

		return ErrInvalidRating
	}

	return nil
}
