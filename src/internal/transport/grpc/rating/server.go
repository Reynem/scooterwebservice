package rating

import (
	"scooterwebservice/internal/services/rating"
	pb "scooterwebservice/pkg/api/proto/rating"
)

type RatingServer struct {
	pb.UnimplementedRatingServiceServer
	service rating.RatingService
}
