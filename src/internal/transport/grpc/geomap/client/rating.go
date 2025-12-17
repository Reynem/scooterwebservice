package client

import (
	"context"
	"fmt"

	"scooterwebservice/internal/services/geomap/models"
	pb "scooterwebservice/pkg/api/proto/rating"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPCRatingClient struct {
	client pb.RatingServiceClient
}

func NewGRPCRatingClient(conn *grpc.ClientConn) *GRPCRatingClient {
	return &GRPCRatingClient{
		client: pb.NewRatingServiceClient(conn),
	}
}

func (c *GRPCRatingClient) GetScooterRating(ctx context.Context, scooterID string) (models.ScooterRating, error) {
	req := &pb.GetScooterRatingRequest{
		ScooterId: scooterID,
	}

	resp, err := c.client.GetScooterRating(ctx, req)
	if err != nil {
		if st, ok := status.FromError(err); ok && st.Code() == codes.NotFound {
			return models.ScooterRating{}, nil
		}

		return models.ScooterRating{}, fmt.Errorf("failed to get rating for scooter %s: %w", scooterID, err)
	}

	return mapRating(resp), nil
}

// --- helpers ---

func mapRating(resp *pb.ScooterRatingResponse) models.ScooterRating {
	categories := make([]models.Category, 0, len(resp.Categories))
	for _, cat := range resp.Categories {
		categories = append(categories, models.Category{
			Name:  cat.Name,
			Key:   cat.Key,
			Stars: int(cat.Stars),
			Score: cat.Score,
		})
	}

	overall := models.OverallRating{
		Stars: int(resp.Overall.Stars),
		Score: resp.Overall.Score,
	}

	return models.ScooterRating{
		Overall:      overall,
		Categories:   categories,
		TotalRatings: int(resp.TotalRatings),
	}
}
