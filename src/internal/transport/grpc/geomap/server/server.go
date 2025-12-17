package server

import (
	"context"
	"net"
	"strconv"

	"scooterwebservice/internal/services/geomap"
	"scooterwebservice/internal/services/geomap/models"
	"scooterwebservice/internal/transport/grpc/interceptor"
	pb "scooterwebservice/pkg/api/proto/geomap"
	"scooterwebservice/pkg/logger"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GeoMapServer struct {
	pb.UnimplementedGeoMapServiceServer
	service    *geomap.GeoMapService
	grpcServer *grpc.Server
	address    string
	port       int
}

func NewGeoMapServer(service *geomap.GeoMapService, address string, port int, lg *logger.Logger) *GeoMapServer {
	gServer := grpc.NewServer(
		grpc.UnaryInterceptor(interceptor.LoggingInterceptor(lg)),
	)
	return &GeoMapServer{
		service:    service,
		grpcServer: gServer,
		address:    address,
		port:       port,
	}
}

func (s *GeoMapServer) Run() error {
	lis, err := net.Listen("tcp", s.address+":"+strconv.Itoa(s.port))
	if err != nil {
		return err
	}

	pb.RegisterGeoMapServiceServer(s.grpcServer, s)

	return s.grpcServer.Serve(lis)
}

func (s *GeoMapServer) Stop() {
	s.grpcServer.GracefulStop()
}

func (s *GeoMapServer) GetInRadius(ctx context.Context, req *pb.GetInRadiusRequest) (*pb.GetInRadiusResponse, error) {
	scooters, err := s.service.GetAllAvailableInRadius(
		ctx,
		req.Latitude,
		req.Longitude,
		req.Radius,
	)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "service error during radius query: %v", err)
	}

	resp := &pb.GetInRadiusResponse{}
	for _, sc := range scooters {
		resp.Scooters = append(resp.Scooters, mapScooterInfoToProto(sc))
	}

	return resp, nil
}

// --- helpers

func mapCategory(cat models.Category) *pb.Category {
	return &pb.Category{
		Name:  cat.Name,
		Key:   cat.Key,
		Stars: int32(cat.Stars),
		Score: cat.Score,
	}
}

func mapScooterInfoToProto(sc models.ScooterInfo) *pb.Scooter {
	return &pb.Scooter{
		Id:            sc.ID,
		Name:          sc.Name,
		CurrentCharge: sc.CurrentCharge,
		Latitude:      sc.Latitude,
		Longitude:     sc.Longitude,
		Status:        sc.Status,
		UpdatedAt:     sc.UpdatedAt.UnixNano(),
		Rating:        mapRating(sc.Rating),
	}
}

func mapRating(rating models.ScooterRating) *pb.ScooterRating {
	categories := make([]*pb.Category, 0, len(rating.Categories))
	for _, cat := range rating.Categories {
		categories = append(categories, mapCategory(cat))
	}

	overall := &pb.OverallRating{
		Stars: int32(rating.Overall.Stars),
		Score: rating.Overall.Score,
	}

	return &pb.ScooterRating{
		Overall:      overall,
		Categories:   categories,
		TotalRatings: int32(rating.TotalRatings),
	}
}
