package client

import (
	"context"
	"fmt"
	"time"

	"scooterwebservice/internal/services/geomap/models"
	pb "scooterwebservice/pkg/api/proto/scooter"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPCScooterClient struct {
	client pb.ScooterServiceClient
}

func NewGRPCScooterClient(conn *grpc.ClientConn) *GRPCScooterClient {
	return &GRPCScooterClient{
		client: pb.NewScooterServiceClient(conn),
	}
}

func (c *GRPCScooterClient) GetAllAvailableScooters(ctx context.Context) ([]models.ScooterInfo, error) {
	req := &pb.GetAllAvailableRequest{}

	resp, err := c.client.GetAllAvailable(ctx, req)
	if err != nil {
		if st, ok := status.FromError(err); ok && st.Code() == codes.NotFound {
			return []models.ScooterInfo{}, nil
		}
		return nil, fmt.Errorf("failed to get all available scooters: %w", err)
	}

	result := make([]models.ScooterInfo, 0, len(resp.Scooters))
	for _, sc := range resp.Scooters {
		result = append(result, mapScooter(sc))
	}

	return result, nil
}

func (c *GRPCScooterClient) GetScooter(ctx context.Context, scooterID string) (models.ScooterInfo, error) {
	req := &pb.GetScooterRequest{
		Id: scooterID,
	}

	resp, err := c.client.GetScooter(ctx, req)
	if err != nil {
		if st, ok := status.FromError(err); ok && st.Code() == codes.NotFound {
			return models.ScooterInfo{}, fmt.Errorf("scooter %s not found: %w", scooterID, err)
		}
		return models.ScooterInfo{}, fmt.Errorf("failed to get scooter %s: %w", scooterID, err)
	}

	if resp.Scooter == nil {
		return models.ScooterInfo{}, fmt.Errorf("received nil scooter for ID %s", scooterID)
	}

	return mapScooter(resp.Scooter), nil
}

// ---helpers

func mapScooterStatus(s pb.ScooterStatus) string {
	switch s {
	case pb.ScooterStatus_AVAILABLE:
		return models.StatusAvailable
	case pb.ScooterStatus_RENTED:
		return models.StatusRented
	case pb.ScooterStatus_BROKEN:
		return models.StatusBroken
	default:
		return models.StatusUnknown
	}
}

func mapScooter(scooter *pb.Scooter) models.ScooterInfo {
	return models.ScooterInfo{
		ID:            scooter.Id,
		Name:          scooter.Name,
		CurrentCharge: scooter.CurrentCharge,
		Latitude:      scooter.Latitude,
		Longitude:     scooter.Longitude,
		Status:        mapScooterStatus(scooter.Status),
		UpdatedAt:     time.Now(),
	}
}
