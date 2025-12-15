package geomap

import (
	"scooterwebservice/pkg/cache"
)

type GeoMapService struct {
	redis *cache.Redis
}

func (s *GeoMapService) initCache() {

}

func (s *GeoMapService) GetAllAvailableInRadius(lat, lon, radius float64) error {

}
