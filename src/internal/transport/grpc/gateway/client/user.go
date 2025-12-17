package client

import (
	"context"
	"scooterwebservice/internal/services/gateway/models"
	pb "scooterwebservice/pkg/api/proto/user"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type UserGRPCClient struct {
	client pb.UserServiceClient
}

func NewUserGateway(conn *grpc.ClientConn) models.UserGateway {
	return &UserGRPCClient{
		client: pb.NewUserServiceClient(conn),
	}
}

func (c *UserGRPCClient) Register(ctx context.Context, nickname, login, password string) (*models.AuthResponse, error) {
	resp, err := c.client.Register(ctx, &pb.RegisterRequest{
		Nickname: nickname,
		Login:    login,
		Password: password,
	})
	if err != nil {
		return nil, err
	}
	return &models.AuthResponse{ID: resp.Id, Token: resp.JwtToken, Success: resp.Success}, nil
}

func (c *UserGRPCClient) Login(ctx context.Context, login, password string) (*models.AuthResponse, error) {
	resp, err := c.client.Login(ctx, &pb.LoginRequest{
		Login:    login,
		Password: password,
	})
	if err != nil {
		return nil, err
	}
	return &models.AuthResponse{ID: resp.Id, Token: resp.JwtToken, Success: resp.Success}, nil
}

func (c *UserGRPCClient) GetUser(ctx context.Context, token string) (*models.User, error) {
	md := metadata.Pairs("authorization", "Bearer "+token)
	ctx = metadata.NewOutgoingContext(ctx, md)
	resp, err := c.client.GetUser(ctx, &pb.GetUserRequest{})
	if err != nil {
		return nil, err
	}
	return &models.User{
		ID:       resp.Id,
		Nickname: resp.Nickname,
		Login:    resp.Login,
		Balance:  float64(resp.Balance),
	}, nil
}

func (c *UserGRPCClient) UpdateBalance(ctx context.Context, userID string, amount float64, reason string) (float64, error) {
	resp, err := c.client.UpdateBalance(ctx, &pb.UpdateBalanceRequest{
		Id:     userID,
		Amount: float32(amount),
		Reason: reason,
	})

	if err != nil {
		return 0, err
	}
	return float64(resp.NewBalance), nil
}

func (c *UserGRPCClient) ValidateToken(ctx context.Context, token string) (string, bool, error) {
	resp, err := c.client.ValidateToken(ctx, &pb.ValidateTokenRequest{JwtToken: token})
	if err != nil {
		return "", false, err
	}
	return resp.Id, resp.Valid, nil
}
