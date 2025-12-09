package interfaces

import (
	"context"

	pb "scooterwebservice/pkg/api/proto/rating"
)

type RatingRepository interface {
	AddRating(ctx context.Context, req *pb.AddRatingRequest) error
	GetScooterRating(ctx context.Context, scooterID string) (*pb.ScooterRatingResponse, error)
}
