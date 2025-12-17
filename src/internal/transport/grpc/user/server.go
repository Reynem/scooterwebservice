package user

import (
	"context"
	"errors"
	"fmt"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	svc "scooterwebservice/internal/services/user"
	"scooterwebservice/internal/services/user/models"
	"scooterwebservice/internal/transport/grpc/user/interceptor"
	pb "scooterwebservice/pkg/api/proto/user"
)

type UserServer struct {
	pb.UnimplementedUserServiceServer
	grpcServer *grpc.Server
	service    *svc.UserService
	address    string
	port       int
}

func NewUserServer(service *svc.UserService, addr string, port int) *UserServer {
	return &UserServer{
		grpcServer: grpc.NewServer(),
		service:    service,
		address:    addr,
		port:       port,
	}
}

func (s *UserServer) Run() error {
	addr := fmt.Sprintf("%s:%d", s.address, s.port)

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	pb.RegisterUserServiceServer(s.grpcServer, s)

	return s.grpcServer.Serve(lis)
}

func (s *UserServer) Stop() {
	s.grpcServer.GracefulStop()
}

func userIDFromContext(ctx context.Context) (string, error) {
	id, ok := ctx.Value(interceptor.UserIDKey).(string)
	if !ok || id == "" {
		return "", status.Error(codes.Unauthenticated, "unauthorized")
	}

	return id, nil
}

func (s *UserServer) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	result, err := s.service.Register(ctx, req.Login, req.Password, req.Nickname)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrEmptyLogin), errors.Is(err, models.ErrEmptyPassword):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		case errors.Is(err, models.ErrUserAlreadyExists):
			return nil, status.Error(codes.AlreadyExists, "user already exists")
		default:
			return nil, status.Error(codes.Internal, "internal error")
		}
	}
	return &pb.RegisterResponse{Id: result.UserID, JwtToken: result.Token, Success: true}, nil
}

func (s *UserServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	result, err := s.service.Login(ctx, req.Login, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrEmptyLogin), errors.Is(err, models.ErrEmptyPassword):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		case errors.Is(err, models.ErrInvalidCredentials):
			return nil, status.Error(codes.Unauthenticated, "invalid credentials")
		default:
			return nil, status.Error(codes.Internal, "internal error")
		}
	}
	return &pb.LoginResponse{Id: result.UserID, JwtToken: result.Token, Success: true}, nil
}

func (s *UserServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	user, err := s.service.GetUserByID(ctx, userID)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrUserNotFound):
			return nil, status.Error(codes.NotFound, "user not found")
		default:
			return nil, status.Error(codes.Internal, "internal error")
		}
	}

	return &pb.GetUserResponse{
		Id:       user.ID,
		Login:    user.Login,
		Nickname: user.Nickname,
		Balance:  float32(user.Balance),
		Success:  true,
	}, nil
}

func (s *UserServer) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	err = s.service.UpdateUserByID(ctx, userID, req.Nickname, req.Login, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrNothingToUpdate):
			return nil, status.Error(codes.InvalidArgument, "nothing to update")
		case errors.Is(err, models.ErrLoginAlreadyTaken):
			return nil, status.Error(codes.AlreadyExists, "login already taken")
		default:
			return nil, status.Error(codes.Internal, "internal error")
		}
	}

	return &pb.UpdateUserResponse{Success: true}, nil
}

func (s *UserServer) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	err = s.service.DeleteUserByID(ctx, userID, req.Confirmation)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrInvalidConfirmation):
			return nil, status.Error(codes.InvalidArgument, "invalid confirmation")
		default:
			return nil, status.Error(codes.Internal, "internal error")
		}
	}

	return &pb.DeleteUserResponse{Success: true}, nil
}

func (s *UserServer) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
	userID, err := s.service.ValidateToken(ctx, req.JwtToken)
	if err != nil {
		return &pb.ValidateTokenResponse{Id: "", Valid: false}, status.Error(codes.Unauthenticated, "invalid token")
	}

	return &pb.ValidateTokenResponse{Id: userID, Valid: true}, nil
}

func (s *UserServer) UpdateBalance(ctx context.Context,
	req *pb.UpdateBalanceRequest) (*pb.UpdateBalanceResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "user id is empty")
	}

	newBalance, err := s.service.UpdateBalance(
		ctx,
		req.Id,
		float64(req.Amount),
	)

	if err != nil {
		switch {
		case errors.Is(err, models.ErrUserNotFound):
			return nil, status.Error(codes.NotFound, "user not found")
		default:
			return nil, status.Error(codes.Internal, "internal error")
		}
	}

	return &pb.UpdateBalanceResponse{
		Success:    true,
		NewBalance: float32(newBalance),
	}, nil
}
