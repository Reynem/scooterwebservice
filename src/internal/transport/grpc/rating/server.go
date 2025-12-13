package rating

import (
	"context"
	"scooterwebservice/internal/services/rating"
	pb "scooterwebservice/pkg/api/proto/rating"
	"scooterwebservice/pkg/logger"
)

type RatingServer struct {
	pb.UnimplementedRatingServiceServer
	service *rating.RatingService
	logger  *logger.Logger
}

func NewServer(service *rating.RatingService, logger *logger.Logger) *RatingServer {
	return &RatingServer{
		service: service,
		logger:  logger,
	}
}

func (s *RatingServer) GetScooterRating(ctx context.Context, req *pb.GetScooterRatingRequest) (*pb.ScooterRatingResponse, error) {
	rating, err := s.service.GetScooterRating(ctx, req.ScooterId)
	if err != nil {
		return nil, err
	}

	return &pb.ScooterRatingResponse{
		ScooterId: rating.ScooterID,
		Overall: &pb.OverallRating{
			Stars: int32(rating.Overall.Stars),
			Score: rating.Overall.Score,
		},
		Categories: []*pb.CategoryRating{
			{
				Name:  rating.Categories[0].Name,
				Key:   rating.Categories[0].Key,
				Stars: int32(rating.Categories[0].Stars),
				Score: rating.Categories[0].Score,
			},
			{
				Name:  rating.Categories[1].Name,
				Key:   rating.Categories[1].Key,
				Stars: int32(rating.Categories[1].Stars),
				Score: rating.Categories[1].Score,
			},
			{
				Name:  rating.Categories[2].Name,
				Key:   rating.Categories[2].Key,
				Stars: int32(rating.Categories[2].Stars),
				Score: rating.Categories[2].Score,
			},
			{
				Name:  rating.Categories[3].Name,
				Key:   rating.Categories[3].Key,
				Stars: int32(rating.Categories[3].Stars),
				Score: rating.Categories[3].Score,
			},
		},
		TotalRatings: int32(rating.TotalRatings),
	}, nil
}
