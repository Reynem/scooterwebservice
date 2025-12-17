package client

import (
	"context"
	"fmt"
	pb "scooterwebservice/pkg/api/proto/user"

	"google.golang.org/grpc"
)

type UserClient struct {
	client pb.UserServiceClient
}

func NewUserClient(conn *grpc.ClientConn) *UserClient {
	return &UserClient{
		client: pb.NewUserServiceClient(conn),
	}
}

func (c *UserClient) UpdateBalance(ctx context.Context, userID string, amount float64, transactionID string, reason string) (float64, error) {
	req := &pb.UpdateBalanceRequest{
		Id:            userID,
		Amount:        float32(amount),
		TransactionId: transactionID,
		Reason:        reason,
	}

	res, err := c.client.UpdateBalance(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("user service update balance failed: %w", err)
	}

	if !res.Success {
		return 0, fmt.Errorf("user service reported failure")
	}

	return float64(res.NewBalance), nil
}
