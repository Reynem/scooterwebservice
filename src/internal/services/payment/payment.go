package service

import (
	"context"
	"fmt"
	"scooterwebservice/internal/services/payment/models"
)

type PaymentService struct {
	userService models.UserServiceClient
}

func NewPaymentService(userService models.UserServiceClient) *PaymentService {
	return &PaymentService{
		userService: userService,
	}
}

func (s *PaymentService) PayForTrip(ctx context.Context, userID string, tripID string, amount float64) error {
	if amount <= 0 {
		return nil
	}

	if _, err := s.userService.UpdateBalance(ctx, userID, amount, tripID, "trip ended"); err != nil {
		return fmt.Errorf("withdraw failed for user %s: %w", userID, err)
	}

	return nil
}
