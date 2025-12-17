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
