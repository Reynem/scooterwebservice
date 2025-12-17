package rating

import (
	"context"
	"fmt"
	"math"
	"scooterwebservice/internal/services/rating/models"
	"scooterwebservice/pkg/logger"
)

var (
	ErrInvalidRating = fmt.Errorf("rating values must be between 1 and 5")
	ErrMissingFields = fmt.Errorf("scooter_id and user_id are required")
	ErrScooterID     = fmt.Errorf("scooter_id is required")
)

const (
	NameClean   = "Чистота"
	NameControl = "Управляемость"
	NameSpeed   = "Скорость"
	NameBrakes  = "Тормоза"

	KeyClean   = "clean"
	KeyControl = "control"
	KeySpeed   = "speed"
	KeyBrakes  = "brakes"
)

type RatingService struct {
	repo models.RatingRepository
}

func NewRatingService(repo models.RatingRepository) *RatingService {
	return &RatingService{
		repo: repo,
	}
}

func (s *RatingService) ProcessEvent(ctx context.Context, event models.RateEvent) error {
	lg := logger.LoggerFromContext(ctx)

	lg.Info(ctx, "got event",
		logger.StringField("scooter_id", event.ScooterID),
		logger.StringField("user_id", event.UserID),
	)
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

	stats, err := s.repo.GetScooterStats(ctx, scooterID)
	if err != nil {
		return models.ScooterRating{}, fmt.Errorf("failed to get scooter rating: %w", err)
	}

	return s.buildRating(scooterID, stats), nil
}

// --- private ---

func (s *RatingService) buildRating(scooterID string, stats models.RatingStats) models.ScooterRating {
	return models.ScooterRating{
		ScooterID:    scooterID,
		TotalRatings: stats.TotalRatings,
		Overall: models.OverallRating{
			Stars: roundToStars(stats.AvgOverall),
			Score: stats.AvgOverall,
		},
		Categories: []models.Category{
			{Name: NameClean, Key: KeyClean, Stars: roundToStars(stats.AvgClean), Score: stats.AvgClean},
			{Name: NameControl, Key: KeyControl, Stars: roundToStars(stats.AvgControl), Score: stats.AvgControl},
			{Name: NameSpeed, Key: KeySpeed, Stars: roundToStars(stats.AvgSpeed), Score: stats.AvgSpeed},
			{Name: NameBrakes, Key: KeyBrakes, Stars: roundToStars(stats.AvgBrakes), Score: stats.AvgBrakes},
		},
	}
}

// --- helpers ---

func validateEvent(event models.RateEvent) error {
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

func roundToStars(score float64) int {
	if score <= 0 {
		return 0
	}

	stars := int(math.Round(score))
	if stars < 1 {
		return 1
	}

	if stars > 5 {
		return 5
	}
	return stars
}
