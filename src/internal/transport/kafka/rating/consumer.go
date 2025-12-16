package rating

import (
	"context"
	"scooterwebservice/internal/services/rating"
	"scooterwebservice/internal/services/rating/models"
)

type RateEventConsumer struct {
	service *rating.RatingService
}

func NewRateEventConsumer(service *rating.RatingService) *RateEventConsumer {
	return &RateEventConsumer{service: service}
}

func (c *RateEventConsumer) Handle(ctx context.Context, event models.KafkaEvent) error {
	return c.service.ProcessEvent(ctx, event)
}
