package client

import (
	"context"
	"fmt"
	"scooterwebservice/internal/services/gateway/models"
	pb "scooterwebservice/pkg/api/proto/geomap"

	"google.golang.org/grpc"
)

type GRPCGeoMapClient struct {
	client pb.GeoMapServiceClient
}

func NewGeoMapGateway(conn *grpc.ClientConn) *GRPCGeoMapClient {
	return &GRPCGeoMapClient{
		client: pb.NewGeoMapServiceClient(conn),
	}
}

func (g *GRPCGeoMapClient) GetScootersInRadius(ctx context.Context, lat float64, lon float64, rad float64) ([]models.Scooter, error) {
	req := &pb.GetInRadiusRequest{
		Latitude:  lat,
		Longitude: lon,
		Radius:    rad,
	}

	resp, err := g.client.GetInRadius(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to call GeoMap service: %w", err)
	}

	domainScooters := make([]models.Scooter, len(resp.Scooters))
	for i, protoScooter := range resp.Scooters {
		domainScooters[i] = (mapProtoScooter(protoScooter))
	}

	return domainScooters, nil
}

func mapProtoScooter(p *pb.Scooter) models.Scooter {
	overallScore := 0.0
	totalRatings := int32(0)
	var categories []models.RatingCategory

	if p.Rating != nil {
		totalRatings = p.Rating.TotalRatings

		if p.Rating.Overall != nil {
			overallScore = p.Rating.Overall.Score
		}

		categories = make([]models.RatingCategory, len(p.Rating.Categories))
		for i, cat := range p.Rating.Categories {
			categories[i] = models.RatingCategory{
				Name:  cat.Name,
				Key:   cat.Key,
				Stars: cat.Stars,
				Score: cat.Score,
			}
		}
	}

	return models.Scooter{
		ID:        p.Id,
		Name:      p.Name,
		Charge:    p.CurrentCharge,
		Latitude:  p.Latitude,
		Longitude: p.Longitude,
		Status:    p.Status,
		UpdatedAt: p.UpdatedAt,
		Rating: models.ScooterRating{
			Overall:      overallScore,
			TotalRatings: totalRatings,
			Categories:   categories,
		},
	}
}
