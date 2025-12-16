package rental

import (
	"context"
	"scooterwebservice/internal/services/rental"
	pb "scooterwebservice/pkg/api/proto/rental"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type RentalServer struct {
	pb.UnimplementedRentalServiceServer
	grpcServer *grpc.Server
	service    *rental.RentalService
	address    string
	port       int
}

func NewServer(service *rental.RentalService, address string, port int) *RentalServer {
	return &RentalServer{
		service:    service,
		grpcServer: grpc.NewServer(),
		address:    address,
		port:       port,
	}
}

func (s *RentalServer) ReserveScooter(ctx context.Context, req *pb.ReserveRequest) (*pb.ReserveResponse, error) {
	trip, err := s.service.ReserveScooter(ctx, req.UserId, req.ScooterId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &pb.ReserveResponse{
		TripId:     trip.ID,
		Status:     pb.TripStatus_TRIP_STATUS_RESERVED,
		ReservedAt: timestamppb.New(trip.ReservedAt),
		ExpiresAt:  timestamppb.New(trip.ExpiresAt),
	}, nil
}
