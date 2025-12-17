package payment

import (
	"context"

	srv "scooterwebservice/internal/services/payment"
	"scooterwebservice/internal/transport/kafka/events"
)

type TripPaymentHandler struct {
	payment *srv.PaymentService
}

func NewTripPaymentHandler(payment *srv.PaymentService) *TripPaymentHandler {
	return &TripPaymentHandler{
		payment: payment,
	}
}

func (h *TripPaymentHandler) Handle(ctx context.Context, e events.TripEvent) error {
	if e.Type != events.EventTripFinished {
		return nil
	}

	return h.payment.PayForTrip(
		ctx,
		e.UserID,
		e.TripID,
		e.TotalPrice,
	)
}
