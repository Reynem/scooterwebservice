package geomap

import (
	"context"
	"scooterwebservice/internal/services/geomap"
	"scooterwebservice/internal/services/geomap/models"
	"scooterwebservice/internal/transport/kafka/events"
)

type RatingEventHandler struct {
	service *geomap.GeoMapService
}

func NewRatingEventHandler(svc *geomap.GeoMapService) *RatingEventHandler {
	return &RatingEventHandler{service: svc}
}

func (h *RatingEventHandler) Handle(ctx context.Context, e events.RateEvent) error {

	return h.service.HandleRatingEvent(ctx, models.RatingEvent{
		ScooterID: e.ScooterID,
	})
}

type TripEventHandler struct {
	service *geomap.GeoMapService
}

func NewTripEventHandler(svc *geomap.GeoMapService) *TripEventHandler {
	return &TripEventHandler{service: svc}
}

func (h *TripEventHandler) Handle(ctx context.Context, e events.TripEvent,
) error {

	var event models.TripEvent

	switch e.Type {
	case events.EventTripReserved:
		event.Type = models.TripReserved
	case events.EventTripStarted:
		event.Type = models.TripStarted
	case events.EventTripFinished:
		event.Type = models.TripFinished
	case events.EventTripCanceled:
		event.Type = models.TripCanceled
	default:
		return nil
	}

	event.ScooterID = e.ScooterID
	event.OccurredAt = e.OccurredAt

	return h.service.HandleTripEvent(ctx, event)
}
