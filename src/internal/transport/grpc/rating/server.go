package rating

import (
	"context"
	"net"
	"scooterwebservice/internal/services/rating"
	"scooterwebservice/internal/transport/grpc/interceptor"
	pb "scooterwebservice/pkg/api/proto/rating"
	"scooterwebservice/pkg/logger"
	"strconv"

	"google.golang.org/grpc"
)

type RatingServer struct {
	pb.UnimplementedRatingServiceServer
	grpcServer *grpc.Server
	service    *rating.RatingService
	address    string
	port       int
}

func NewServer(service *rating.RatingService, address string, port int, lg *logger.Logger) *RatingServer {
	gServer := grpc.NewServer(
		grpc.UnaryInterceptor(interceptor.LoggingInterceptor(lg)),
	)

	return &RatingServer{
		service:    service,
		grpcServer: gServer,
		address:    address,
		port:       port,
	}
}

func (s *RatingServer) Run() error {
	lis, err := net.Listen("tcp", s.address+":"+strconv.Itoa(s.port))
	if err != nil {
		return err
	}

	pb.RegisterRatingServiceServer(s.grpcServer, s)

	return s.grpcServer.Serve(lis)
}

func (s *RatingServer) Stop() {
	s.grpcServer.GracefulStop()
}

func (s *RatingServer) GetScooterRating(ctx context.Context, req *pb.GetScooterRatingRequest) (*pb.ScooterRatingResponse, error) {
	lg := logger.LoggerFromContext(ctx)
	lg.Info(ctx, "Handling GetScooterRating request")

	rating, err := s.service.GetScooterRating(ctx, req.ScooterId)
	if err != nil {
		lg.Error(ctx, "GetScooterRating", logger.StringField("err", err.Error()))
		return nil, err
	}

	lg.Info(ctx, "GetScooterRating response")

	return &pb.ScooterRatingResponse{
		ScooterId: rating.ScooterID,
		Overall: &pb.OverallRating{
			Stars: int32(rating.Overall.Stars),
			Score: rating.Overall.Score,
		},
		Categories: []*pb.CategoryRating{
			{
				Name:  rating.Categories[0].Name,
				Key:   rating.Categories[0].Key,
				Stars: int32(rating.Categories[0].Stars),
				Score: rating.Categories[0].Score,
			},
			{
				Name:  rating.Categories[1].Name,
				Key:   rating.Categories[1].Key,
				Stars: int32(rating.Categories[1].Stars),
				Score: rating.Categories[1].Score,
			},
			{
				Name:  rating.Categories[2].Name,
				Key:   rating.Categories[2].Key,
				Stars: int32(rating.Categories[2].Stars),
				Score: rating.Categories[2].Score,
			},
			{
				Name:  rating.Categories[3].Name,
				Key:   rating.Categories[3].Key,
				Stars: int32(rating.Categories[3].Stars),
				Score: rating.Categories[3].Score,
			},
		},
		TotalRatings: int32(rating.TotalRatings),
	}, nil
}
