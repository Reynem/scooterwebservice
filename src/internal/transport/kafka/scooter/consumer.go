package scooter

import (
	"context"

	"scooterwebservice/internal/services/scooter"
	"scooterwebservice/internal/transport/kafka/events"
)

type TripEventConsumer struct {
	scooterService *scooter.ScooterService
}

func NewTripEventConsumer(svc *scooter.ScooterService) *TripEventConsumer {
	return &TripEventConsumer{
		scooterService: svc,
	}
}

func (c *TripEventConsumer) Handle(ctx context.Context, event events.TripEvent) error {
	switch event.Type {

	case events.EventTripReserved:
		return c.scooterService.UpdateScooterStatus(
			ctx,
			event.ScooterID,
			events.StatusRented,
		)

	case events.EventTripStarted:
		return c.scooterService.UpdateScooterStatus(
			ctx,
			event.ScooterID,
			events.StatusRented,
		)

	case events.EventTripFinished:
		if err := c.scooterService.UpdateScooterStatus(
			ctx,
			event.ScooterID,
			events.StatusAvailable,
		); err != nil {
			return err
		}

		return c.scooterService.UpdateScooterLocation(
			ctx,
			event.ScooterID,
			event.Latitude,
			event.Longitude,
		)

	case events.EventTripCanceled:
		return c.scooterService.UpdateScooterStatus(
			ctx,
			event.ScooterID,
			events.StatusAvailable,
		)

	}

	return nil
}
