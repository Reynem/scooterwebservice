package models

import (
	"context"
)

type GeoMapGateway interface {
	GetScootersInRadius(ctx context.Context, lat float64, lon float64, rad float64) ([]Scooter, error)
}

type RentalGateway interface {
}

type UserGateway interface {
}
