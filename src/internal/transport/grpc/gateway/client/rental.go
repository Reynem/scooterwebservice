package client

import (
	"context"
	"fmt"
	"scooterwebservice/internal/services/gateway/models"
	pb "scooterwebservice/pkg/api/proto/rental"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type GRPCRentalClient struct {
	client pb.RentalServiceClient
}

func NewRentalGateway(conn *grpc.ClientConn) *GRPCRentalClient {
	return &GRPCRentalClient{
		client: pb.NewRentalServiceClient(conn),
	}
}

func (r *GRPCRentalClient) Reserve(ctx context.Context, userID, scooterID string) (*models.ReserveResponse, error) {
	resp, err := r.client.ReserveScooter(ctx, &pb.ReserveRequest{
		UserId:    userID,
		ScooterId: scooterID,
	})
	if err != nil {
		return nil, fmt.Errorf("reserve scooter failed: %w", err)
	}

	return &models.ReserveResponse{
		TripID:     resp.GetTripId(),
		Status:     toDomainStatus(resp.GetStatus()),
		ReservedAt: resp.GetReservedAt().AsTime(),
		ExpiresAt:  resp.GetExpiresAt().AsTime(),
	}, nil
}

func (r *GRPCRentalClient) Start(ctx context.Context, tripID, userID string, lat, lon float64) (*models.Trip, error) {
	resp, err := r.client.StartTrip(ctx, &pb.StartTripRequest{
		TripId:    tripID,
		UserId:    userID,
		Latitude:  lat,
		Longitude: lon,
	})
	if err != nil {
		return nil, fmt.Errorf("start trip failed: %w", err)
	}

	if !resp.GetSuccess() {
		return nil, fmt.Errorf("start trip business logic failed: %s", resp.GetErrorMessage())
	}

	return mapTripToDomain(resp.GetTrip()), nil
}

func (r *GRPCRentalClient) End(ctx context.Context, tripID, userID string, lat, lon float64) (*models.Trip, error) {
	resp, err := r.client.EndTrip(ctx, &pb.EndTripRequest{
		TripId:    tripID,
		UserId:    userID,
		Latitude:  lat,
		Longitude: lon,
	})

	if err != nil {
		return nil, fmt.Errorf("end trip failed: %w", err)
	}

	if !resp.GetSuccess() {
		return nil, fmt.Errorf("end trip business logic failed: %s", resp.GetErrorMessage())
	}

	return mapTripToDomain(resp.GetTrip()), nil
}

func (r *GRPCRentalClient) CancelReserve(ctx context.Context, tripID, userID string) error {
	resp, err := r.client.CancelReservation(ctx, &pb.CancelReservationRequest{
		TripId: tripID,
		UserId: userID,
	})
	if err != nil {
		return fmt.Errorf("cancel reservation failed: %w", err)
	}

	if !resp.GetSuccess() {
		return fmt.Errorf("cancellation unsuccessful (trip already started or finished)")
	}

	return nil
}

func (r *GRPCRentalClient) GetActive(ctx context.Context, userID string) (*models.Trip, error) {
	resp, err := r.client.GetActiveTrip(ctx, &pb.GetActiveTripRequest{
		UserId: userID,
	})
	if err != nil {
		return nil, fmt.Errorf("get active trip failed: %w", err)
	}

	if resp.GetTrip() == nil {
		return nil, nil
	}

	return mapTripToDomain(resp.GetTrip()), nil
}

func (r *GRPCRentalClient) GetHistory(ctx context.Context, userID string, page int32, limit int32) ([]*models.Trip, int32, error) {
	resp, err := r.client.GetTripHistory(ctx, &pb.GetTripHistoryRequest{
		UserId: userID,
		Page:   page,
		Limit:  limit,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("get trip history failed: %w", err)
	}

	domainTrips := make([]*models.Trip, len(resp.GetTrips()))
	for i, pTrip := range resp.GetTrips() {
		domainTrips[i] = mapTripToDomain(pTrip)
	}

	return domainTrips, resp.GetTotal(), nil
}

// --- heplers ---
func toDomainStatus(status pb.TripStatus) models.TripStatus {
	switch status {
	case pb.TripStatus_TRIP_STATUS_ACTIVE:
		return models.StatusActive
	case pb.TripStatus_TRIP_STATUS_FINISHED:
		return models.StatusFinished
	case pb.TripStatus_TRIP_STATUS_CANCELED:
		return models.StatusCanceled
	case pb.TripStatus_TRIP_STATUS_RESERVED:
		fallthrough
	default:
		return models.StatusReserved
	}
}

func protoTimeToTime(ts *timestamppb.Timestamp) *time.Time {
	if ts == nil || ts.Seconds == 0 {
		return nil
	}
	t := ts.AsTime()
	return &t
}

func mapTripToDomain(pTrip *pb.Trip) *models.Trip {
	if pTrip == nil {
		return nil
	}

	reservedAt := pTrip.GetReservedAt().AsTime()
	expiresAt := pTrip.GetExpiresAt().AsTime()

	startedAt := protoTimeToTime(pTrip.GetStartedAt())
	endedAt := protoTimeToTime(pTrip.GetEndedAt())

	return &models.Trip{
		ID:             pTrip.GetId(),
		UserID:         pTrip.GetUserId(),
		ScooterID:      pTrip.GetScooterId(),
		Status:         toDomainStatus(pTrip.GetStatus()),
		ReservedAt:     reservedAt,
		ExpiresAt:      expiresAt,
		StartedAt:      startedAt,
		EndedAt:        endedAt,
		StartLatitude:  pTrip.GetStartLatitude(),
		StartLongitude: pTrip.GetStartLongitude(),
		EndLatitude:    pTrip.GetEndLatitude(),
		EndLongitude:   pTrip.GetEndLongitude(),
		TotalDistance:  pTrip.GetTotalDistance(),
		TotalCost:      pTrip.GetTotalCost(),
	}
}
