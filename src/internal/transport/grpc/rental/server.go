package rental

import (
	"context"
	"errors"
	"net"
	"scooterwebservice/internal/services/rental"
	"scooterwebservice/internal/services/rental/models"
	pb "scooterwebservice/pkg/api/proto/rental"
	"scooterwebservice/pkg/logger"
	"strconv"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func LoggingInterceptor(lg *logger.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {

		md, ok := metadata.FromIncomingContext(ctx)
		reqID := "-"
		if ok {
			if ids := md.Get("x-request-id"); len(ids) > 0 {
				reqID = ids[0]
			}
		}

		ctx = logger.WithRequestID(ctx, reqID)
		ctx = context.WithValue(ctx, logger.LoggerKey, lg)

		return handler(ctx, req)
	}
}

type RentalServer struct {
	pb.UnimplementedRentalServiceServer
	grpcServer *grpc.Server
	lg         *logger.Logger
	service    *rental.RentalService
	address    string
	port       int
}

func NewRentalServer(service *rental.RentalService, lg *logger.Logger, address string, port int) *RentalServer {
	gServer := grpc.NewServer(
		grpc.UnaryInterceptor(LoggingInterceptor(lg)),
	)

	return &RentalServer{
		service:    service,
		lg:         lg,
		grpcServer: gServer,
		address:    address,
		port:       port,
	}
}

func (s *RentalServer) Run() error {
	lis, err := net.Listen("tcp", s.address+":"+strconv.Itoa(s.port))
	if err != nil {
		return err
	}

	pb.RegisterRentalServiceServer(s.grpcServer, s)

	return s.grpcServer.Serve(lis)
}

func (s *RentalServer) Stop() {
	s.grpcServer.GracefulStop()
}

func (s *RentalServer) ReserveScooter(ctx context.Context, req *pb.ReserveRequest) (*pb.ReserveResponse, error) {
	trip, err := s.service.ReserveScooter(ctx, req.UserId, req.ScooterId)
	if err != nil {
		return nil, mapServiceErrorToGRPC(err)
	}

	return &pb.ReserveResponse{
		TripId:     trip.ID,
		Status:     mapTripStatus(trip.Status),
		ReservedAt: timestamppb.New(trip.ReservedAt),
		ExpiresAt:  timestamppb.New(trip.ExpiresAt),
	}, nil
}

func (s *RentalServer) StartTrip(ctx context.Context, req *pb.StartTripRequest) (*pb.TripResponse, error) {
	trip, err := s.service.StartTrip(ctx, req.TripId, req.UserId, req.Latitude, req.Longitude)
	if err != nil {
		return nil, mapServiceErrorToGRPC(err)
	}

	return &pb.TripResponse{
		Trip:    mapTripToProto(trip),
		Success: true,
	}, nil
}

func (s *RentalServer) EndTrip(ctx context.Context, req *pb.EndTripRequest) (*pb.TripResponse, error) {
	trip, err := s.service.EndTrip(ctx, req.TripId, req.UserId, req.Latitude, req.Longitude)
	if err != nil {
		return nil, mapServiceErrorToGRPC(err)
	}

	return &pb.TripResponse{
		Trip:    mapTripToProto(trip),
		Success: true,
	}, nil
}

func (s *RentalServer) CancelReservation(ctx context.Context, req *pb.CancelReservationRequest) (*pb.CancelReservationResponse, error) {
	err := s.service.CancelReservation(ctx, req.TripId, req.UserId)
	if err != nil {
		return nil, mapServiceErrorToGRPC(err)
	}

	return &pb.CancelReservationResponse{
		Success: true,
	}, nil
}

func (s *RentalServer) GetActiveTrip(ctx context.Context, req *pb.GetActiveTripRequest) (*pb.TripResponse, error) {
	trip, err := s.service.GetActiveTrip(ctx, req.UserId)
	if err != nil {
		if errors.Is(err, models.ErrTripNotFound) {
			return &pb.TripResponse{
				Success:      false,
				ErrorMessage: "No active trip found for user",
			}, nil
		}
		return nil, mapServiceErrorToGRPC(err)
	}

	return &pb.TripResponse{
		Trip:    mapTripToProto(trip),
		Success: true,
	}, nil
}

func (s *RentalServer) GetTripHistory(ctx context.Context, req *pb.GetTripHistoryRequest) (*pb.GetTripHistoryResponse, error) {
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 10
	}

	page := int(req.Page)
	if page < 1 {
		page = 1
	}

	offset := (page - 1) * limit

	trips, total, err := s.service.GetTripHistory(ctx, req.UserId, limit, offset)
	if err != nil {
		return nil, mapServiceErrorToGRPC(err)
	}

	protoTrips := make([]*pb.Trip, len(trips))
	for i, trip := range trips {
		protoTrips[i] = mapTripToProto(trip)
	}

	return &pb.GetTripHistoryResponse{
		Trips: protoTrips,
		Total: int32(total),
		Page:  int32(page),
		Limit: int32(limit),
	}, nil
}

// --- helpers ---

func mapServiceErrorToGRPC(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, models.ErrEmptyFields) || errors.Is(err, models.ErrMissingStartTime) {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	if errors.Is(err, models.ErrInvalidTripState) || errors.Is(err, models.ErrUserHasActiveTrip) {
		return status.Error(codes.FailedPrecondition, err.Error())
	}

	if errors.Is(err, models.ErrTripNotFound) {
		return status.Error(codes.NotFound, err.Error())
	}
	return status.Error(codes.Internal, "Internal service error: "+err.Error())
}

func mapTripStatus(status models.TripStatus) pb.TripStatus {
	switch status {
	case models.TripStatusReserved:
		return pb.TripStatus_TRIP_STATUS_RESERVED
	case models.TripStatusActive:
		return pb.TripStatus_TRIP_STATUS_ACTIVE
	case models.TripStatusFinished:
		return pb.TripStatus_TRIP_STATUS_FINISHED
	case models.TripStatusCanceled:
		return pb.TripStatus_TRIP_STATUS_CANCELED
	default:
		return pb.TripStatus_TRIP_STATUS_CANCELED
	}
}

func mapTripToProto(trip *models.Trip) *pb.Trip {
	p := &pb.Trip{
		Id:         trip.ID,
		UserId:     trip.UserID,
		ScooterId:  trip.ScooterID,
		Status:     mapTripStatus(trip.Status),
		ReservedAt: timestamppb.New(trip.ReservedAt),
		ExpiresAt:  timestamppb.New(trip.ExpiresAt),
	}

	if trip.StartedAt != nil && !trip.StartedAt.IsZero() {
		p.StartedAt = timestamppb.New(*trip.StartedAt)
		p.StartLatitude = trip.StartLatitude
		p.StartLongitude = trip.StartLongitude
	}

	if trip.EndedAt != nil && !trip.EndedAt.IsZero() {
		p.EndedAt = timestamppb.New(*trip.EndedAt)
		if trip.EndLatitude != nil {
			p.EndLatitude = *trip.EndLatitude
		}
		if trip.EndLongitude != nil {
			p.EndLongitude = *trip.EndLongitude
		}
		p.TotalCost = trip.TotalCost
		p.TotalDistance = trip.TotalDistance
	}

	return p
}
