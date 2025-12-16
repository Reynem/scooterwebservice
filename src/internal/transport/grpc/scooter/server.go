package scooter

import (
	"context"
	"errors"
	"fmt"
	"net"
	"scooterwebservice/internal/services/scooter"
	"scooterwebservice/internal/services/scooter/models"
	pb "scooterwebservice/pkg/api/proto/scooter"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrScooterNotFound = errors.New("scooter not found")
)

type ScooterServer struct {
	pb.UnimplementedScooterServiceServer
	grpcServer *grpc.Server
	service    *scooter.ScooterService
	address    string
	port       int
}

func NewServer(service *scooter.ScooterService, address string, port int) *ScooterServer {
	return &ScooterServer{
		service:    service,
		grpcServer: grpc.NewServer(),
		address:    address,
		port:       port,
	}
}

func (s *ScooterServer) Run() error {
	addr := fmt.Sprintf("%s:%d", s.address, s.port)

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	pb.RegisterScooterServiceServer(s.grpcServer, s)

	return s.grpcServer.Serve(lis)
}

func (s *ScooterServer) Stop() {
	s.grpcServer.GracefulStop()
}

func (s *ScooterServer) Create(ctx context.Context, req *pb.CreateScooterRequest) (*pb.CreateScooterResponse, error) {
	id := uuid.New().String()

	scooter := &models.Scooter{
		ID:            id,
		Name:          req.Name,
		CurrentCharge: req.CurrentCharge,
		Latitude:      req.Latitude,
		Longitude:     req.Longitude,
		Status:        models.StatusAvailable,
	}

	if err := s.service.CreateScooter(ctx, scooter); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.CreateScooterResponse{Id: id, Success: true}, nil
}

func (s *ScooterServer) Get(ctx context.Context, req *pb.GetScooterRequest) (*pb.GetScooterResponse, error) {
	scooter, err := s.service.GetScooter(ctx, req.Id)

	if err != nil {
		if err == ErrScooterNotFound {
			return nil, status.Error(codes.NotFound, err.Error())
		}

		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.GetScooterResponse{
		Scooter: toProtoScooter(scooter),
	}, nil
}

func (s *ScooterServer) GetAllAvailable(ctx context.Context, req *pb.GetAllAvailableRequest) (*pb.GetAllAvailableResponse, error) {
	scooters, err := s.service.GetAllAvailableScooters(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	protoScooters := make([]*pb.Scooter, 0, len(scooters))
	for _, scooter := range scooters {
		protoScooters = append(protoScooters, toProtoScooter(scooter))
	}

	return &pb.GetAllAvailableResponse{
		Scooters: protoScooters,
	}, nil
}

func (s *ScooterServer) Update(ctx context.Context, req *pb.UpdateScooterRequest) (*pb.UpdateScooterResponse, error) {
	scooter, err := s.service.GetScooter(ctx, req.Id)

	if err != nil {
		if errors.Is(err, ErrScooterNotFound) {
			return nil, status.Error(codes.NotFound, "scooter not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	if req.Name != nil {
		scooter.Name = *req.Name
	}

	if req.CurrentCharge != nil {
		scooter.CurrentCharge = *req.CurrentCharge
	}

	if req.Latitude != nil {
		scooter.Latitude = *req.Latitude
	}

	if req.Longitude != nil {
		scooter.Longitude = *req.Longitude
	}

	if req.Status != nil {
		scooter.Status = fromProtoStatus(*req.Status)
	}

	if err := s.service.UpdateScooter(ctx, scooter); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.UpdateScooterResponse{
		Success: true,
	}, nil
}

func (s *ScooterServer) Delete(ctx context.Context, req *pb.DeleteScooterRequest) (*pb.DeleteScooterResponse, error) {
	err := s.service.DeleteScooter(ctx, req.Id)

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.DeleteScooterResponse{
		Success: true,
	}, nil
}

func (s *ScooterServer) UpdateStatus(ctx context.Context, req *pb.UpdateScooterStatusRequest) (*pb.UpdateScooterStatusResponse, error) {
	err := s.service.UpdateScooterStatus(ctx, req.Id, fromProtoStatus(req.Status))

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.UpdateScooterStatusResponse{
		Success: true,
	}, nil
}

func (s *ScooterServer) UpdateLocation(ctx context.Context, req *pb.UpdateScooterLocationRequest) (*pb.UpdateScooterLocationResponse, error) {
	err := s.service.UpdateScooterLocation(ctx, req.Id, req.Latitude, req.Longitude)

	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprint(err))
	}

	return &pb.UpdateScooterLocationResponse{
		Success: true,
	}, nil
}

// --- helpers ---

func toProtoStatus(status string) pb.ScooterStatus {
	switch status {
	case models.StatusAvailable:
		return pb.ScooterStatus_AVAILABLE
	case models.StatusRented:
		return pb.ScooterStatus_RENTED
	case models.StatusBroken:
		return pb.ScooterStatus_BROKEN
	default:
		return pb.ScooterStatus_UNKNOWN
	}
}

func fromProtoStatus(status pb.ScooterStatus) string {
	switch status {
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

func toProtoScooter(s *models.Scooter) *pb.Scooter {
	return &pb.Scooter{
		Id:            s.ID,
		Name:          s.Name,
		CurrentCharge: s.CurrentCharge,
		Latitude:      s.Latitude,
		Longitude:     s.Longitude,
		Status:        toProtoStatus(s.Status),
	}
}
