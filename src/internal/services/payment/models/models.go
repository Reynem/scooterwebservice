package models

import "context"

type UserServiceClient interface {
	UpdateBalance(ctx context.Context, userID string, amount float64, transactionID string, reason string) (float64, error)
}
