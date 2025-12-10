package interfaces

import "context"

type TripRepository interface {
	GetTripsByUser(ctx context.Context, uuid string)
}
