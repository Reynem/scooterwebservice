package manager

import (
	"scooterwebservice/internal/services/rental/models"
	"sync"
)

type TripManager struct {
	mu sync.Mutex

	activeByUser    map[string]string
	activeByScooter map[string]string
}

func NewTripManager() *TripManager {
	return &TripManager{
		activeByUser:    make(map[string]string),
		activeByScooter: make(map[string]string),
	}
}

func (m *TripManager) Reserve(userID, scooterID, tripID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.activeByUser[userID]; ok {
		return models.ErrUserHasActiveTrip
	}

	if _, ok := m.activeByScooter[scooterID]; ok {
		return models.ErrScooterNotAvailable
	}

	m.activeByUser[userID] = tripID
	m.activeByScooter[scooterID] = tripID

	return nil
}

func (m *TripManager) Release(userID, scooterID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.activeByUser, userID)
	delete(m.activeByScooter, scooterID)
}
