package rating

import (
	"context"
	"fmt"
	"scooterwebservice/internal/services/rating/interfaces"
	pb "scooterwebservice/pkg/api/proto/rating"
	"scooterwebservice/pkg/logger"
)

type RatingService struct {
	pb.UnimplementedRatingServiceServer
	repo interfaces.RatingRepository
}

func NewRatingService(repo interfaces.RatingRepository) *RatingService {
	return &RatingService{
		repo: repo,
	}
}

func (s *RatingService) AddRating(ctx context.Context, req *pb.AddRatingRequest) (*pb.ScooterRatingResponse, error) {
	log := logger.LoggerFromContext(ctx)

	if req.ScooterId == "" || req.UserId == "" {
		log.Error(ctx, "missing scooter_id or user_id", logger.StringField("scooter_id", req.ScooterId), logger.StringField("user_id", req.UserId))

		return nil, fmt.Errorf("scooter_id and user_id req")
	}

	if err := s.repo.AddRating(ctx, req); err != nil {
		log.Error(ctx, "failed to add rating", logger.StringField("err", err.Error()))

		return nil, fmt.Errorf("failed to add rating: %w", err)
	}

	rating, err := s.repo.GetScooterRating(ctx, req.ScooterId)
	if err != nil {
		log.Error(ctx, "failed to get rating after add", logger.StringField("err", err.Error()))

		return nil, fmt.Errorf("failed to get rating: %w", err)
	}

	log.Info(ctx, "rating added successfully", logger.StringField("scooter_id", req.ScooterId), logger.StringField("user_id", req.UserId))
	return rating, nil
}

func (s *RatingService) GetScooterRating(ctx context.Context, req *pb.GetScooterRatingRequest) (*pb.ScooterRatingResponse, error) {
	log := logger.LoggerFromContext(ctx)

	if req.ScooterId == "" {
		log.Error(ctx, "missing scooter_id in GetScooterRating")

		return nil, fmt.Errorf("scooter_id req")
	}

	rating, err := s.repo.GetScooterRating(ctx, req.ScooterId)
	if err != nil {
		log.Error(ctx, "failed to get rating", logger.StringField("err", err.Error()))

		return nil, fmt.Errorf("failed to get rating: %w", err)
	}

	log.Info(ctx, "rating fetched successfully", logger.StringField("scooter_id", req.ScooterId))

	return rating, nil
}
