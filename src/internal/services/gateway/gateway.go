package gateway

import (
	"context"
	"scooterwebservice/internal/services/gateway/models"
)

type GeoMapService struct {
	geoMap models.GeoMapGateway
}

func NewGeoMapService(geoMap models.GeoMapGateway) *GeoMapService {
	return &GeoMapService{geoMap: geoMap}
}

func (s *GeoMapService) GetScootersInRadius(ctx context.Context, lat float64, lon float64, rad float64) ([]models.Scooter, error) {
	return s.geoMap.GetScootersInRadius(ctx, lat, lon, rad)
}

type RentalService struct {
	rental models.RentalGateway
}

func NewRentalService(rental models.RentalGateway) *RentalService {
	return &RentalService{rental: rental}
}

func (s *RentalService) Reserve(ctx context.Context, userID, scooterID string) (*models.ReserveResponse, error) {
	return s.rental.Reserve(ctx, userID, scooterID)
}

func (s *RentalService) CancelReserve(ctx context.Context, tripID, userID string) error {
	return s.rental.CancelReserve(ctx, tripID, userID)
}

func (s *RentalService) Start(ctx context.Context, tripID, userID string, lat, lon float64) (*models.Trip, error) {
	return s.rental.Start(ctx, tripID, userID, lat, lon)
}

func (s *RentalService) End(ctx context.Context, tripID, userID string, lat, lon float64) (*models.Trip, error) {
	return s.rental.End(ctx, tripID, userID, lat, lon)
}

func (s *RentalService) GetActive(ctx context.Context, userID string) (*models.Trip, error) {
	return s.rental.GetActive(ctx, userID)
}

func (s *RentalService) GetHistory(ctx context.Context, userID string, page, limit int32) ([]*models.Trip, int32, error) {
	return s.rental.GetHistory(ctx, userID, page, limit)
}
