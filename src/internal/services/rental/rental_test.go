package rental_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"scooterwebservice/internal/services/rental"
	"scooterwebservice/internal/services/rental/models"
	"scooterwebservice/internal/transport/kafka/events"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// --- Mock ---

type MockTripRepository struct {
	mock.Mock
}

func (m *MockTripRepository) CreateAtomic(ctx context.Context, trip *models.Trip) error {
	args := m.Called(ctx, trip)
	return args.Error(0)
}

func (m *MockTripRepository) Update(ctx context.Context, trip *models.Trip) error {
	args := m.Called(ctx, trip)
	return args.Error(0)
}

func (m *MockTripRepository) GetByID(ctx context.Context, id string) (*models.Trip, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Trip), args.Error(1)
}

func (m *MockTripRepository) GetActiveByUser(ctx context.Context, userID string) (*models.Trip, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Trip), args.Error(1)
}

func (m *MockTripRepository) GetHistoryByUser(ctx context.Context, userID string, limit, offset int) ([]*models.Trip, int, error) {
	args := m.Called(ctx, userID, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Int(1), args.Error(2)
	}
	return args.Get(0).([]*models.Trip), args.Int(1), args.Error(2)
}

type MockKafkaProducer struct {
	mock.Mock
}

func (m *MockKafkaProducer) Publish(ctx context.Context, event events.TripEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

const (
	TestUserID         = "user-123"
	TestScooterID      = "scooter-A"
	TestTripID         = "trip-XYZ"
	TestPriceMin       = 0.5
	TestPriceBase      = 10.0
	TestReservationTTL = 5 * time.Minute
)

func TestRentalService_ReserveScooter(t *testing.T) {
	tests := []struct {
		name           string
		mockRepoSetup  func(*MockTripRepository)
		mockKafkaSetup func(*MockKafkaProducer)
		wantErr        error
	}{
		{
			name: "success",
			mockRepoSetup: func(m *MockTripRepository) {
				m.On("CreateAtomic", mock.Anything, mock.AnythingOfType("*models.Trip")).Return(nil)
			},
			mockKafkaSetup: func(m *MockKafkaProducer) {
				m.On("Publish", mock.Anything, mock.MatchedBy(func(e events.TripEvent) bool {
					return e.Type == events.EventTripReserved && e.UserID == TestUserID
				})).Return(nil)
			},
			wantErr: nil,
		},
		{
			name: "repository error",
			mockRepoSetup: func(m *MockTripRepository) {
				m.On("CreateAtomic", mock.Anything, mock.AnythingOfType("*models.Trip")).Return(errors.New("db error"))
			},
			mockKafkaSetup: func(m *MockKafkaProducer) {
				m.AssertNotCalled(t, "Publish")
			},
			wantErr: errors.New("db error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(MockTripRepository)
			kafkaProducer := new(MockKafkaProducer)
			tt.mockRepoSetup(repo)
			tt.mockKafkaSetup(kafkaProducer)

			service := rental.NewRentalService(repo, kafkaProducer, TestReservationTTL, TestPriceMin, TestPriceBase)

			trip, err := service.ReserveScooter(context.Background(), TestUserID, TestScooterID)

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr.Error())
			} else {
				require.NoError(t, err)
				assert.Equal(t, models.TripStatusReserved, trip.Status)
			}

			repo.AssertExpectations(t)
			kafkaProducer.AssertExpectations(t)
		})
	}
}

func TestRentalService_StartTrip(t *testing.T) {
	reservedTrip := &models.Trip{
		ID:        TestTripID,
		UserID:    TestUserID,
		ScooterID: TestScooterID,
		Status:    models.TripStatusReserved,
	}

	tests := []struct {
		name          string
		mockTrip      *models.Trip
		mockRepoSetup func(*MockTripRepository)
		wantErr       error
	}{
		{
			name:     "success",
			mockTrip: reservedTrip,
			mockRepoSetup: func(m *MockTripRepository) {
				m.On("GetByID", mock.Anything, TestTripID).Return(reservedTrip, nil)
				m.On("Update", mock.Anything, mock.MatchedBy(func(trip *models.Trip) bool {
					return trip.Status == models.TripStatusActive && trip.StartedAt != nil
				})).Return(nil)
			},
			wantErr: nil,
		},
		{
			name:     "invalid state (already active)",
			mockTrip: &models.Trip{ID: TestTripID, UserID: TestUserID, Status: models.TripStatusActive},
			mockRepoSetup: func(m *MockTripRepository) {
				m.On("GetByID", mock.Anything, TestTripID).Return(&models.Trip{ID: TestTripID, UserID: TestUserID, Status: models.TripStatusActive}, nil)
			},
			wantErr: models.ErrInvalidTripState,
		},
		{
			name:     "user mismatch",
			mockTrip: &models.Trip{ID: TestTripID, UserID: "other-user", Status: models.TripStatusReserved},
			mockRepoSetup: func(m *MockTripRepository) {
				m.On("GetByID", mock.Anything, TestTripID).Return(&models.Trip{ID: TestTripID, UserID: "other-user", Status: models.TripStatusReserved}, nil)
			},
			wantErr: models.ErrInvalidTripState,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(MockTripRepository)
			kafkaProducer := new(MockKafkaProducer)
			tt.mockRepoSetup(repo)

			if tt.wantErr == nil {
				kafkaProducer.On("Publish", mock.Anything, mock.MatchedBy(func(e events.TripEvent) bool {
					return e.Type == events.EventTripStarted
				})).Return(nil)
			}

			service := rental.NewRentalService(repo, kafkaProducer, TestReservationTTL, TestPriceMin, TestPriceBase)

			_, err := service.StartTrip(context.Background(), TestTripID, TestUserID, 55.75, 37.61)

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.Equal(t, tt.wantErr, err)
				kafkaProducer.AssertNotCalled(t, "Publish", mock.Anything, mock.Anything)
			} else {
				require.NoError(t, err)
				kafkaProducer.AssertCalled(t, "Publish", mock.Anything, mock.AnythingOfType("events.TripEvent"))
			}

			repo.AssertExpectations(t)
		})
	}
}

func TestRentalService_EndTrip(t *testing.T) {
	startTime := time.Now().Add(-20 * time.Minute)
	startPtr := &startTime
	wantCost := 20.00

	activeTrip := &models.Trip{
		ID:             TestTripID,
		UserID:         TestUserID,
		ScooterID:      TestScooterID,
		Status:         models.TripStatusActive,
		StartedAt:      startPtr,
		StartLatitude:  55.7512,
		StartLongitude: 37.6173,
	}

	tests := []struct {
		name          string
		tripToReturn  *models.Trip
		callingUserID string
		mockRepoSetup func(*MockTripRepository)
		wantErr       error
	}{
		{
			name:          "success and correct cost calculation",
			tripToReturn:  activeTrip,
			callingUserID: TestUserID,
			mockRepoSetup: func(m *MockTripRepository) {
				m.On("GetByID", mock.Anything, TestTripID).Return(activeTrip, nil)

				m.On("Update", mock.Anything, mock.MatchedBy(func(trip *models.Trip) bool {
					return trip.Status == models.TripStatusFinished && assert.InDelta(t, wantCost, trip.TotalCost, 0.001)
				})).Return(nil)
			},
			wantErr: nil,
		},
		{
			name:          "invalid state (reserved)",
			tripToReturn:  &models.Trip{ID: TestTripID, UserID: TestUserID, Status: models.TripStatusReserved},
			callingUserID: TestUserID,
			mockRepoSetup: func(m *MockTripRepository) {
				m.On("GetByID", mock.Anything, TestTripID).Return(&models.Trip{ID: TestTripID, UserID: TestUserID, Status: models.TripStatusReserved}, nil)
			},
			wantErr: models.ErrInvalidTripState,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(MockTripRepository)
			kafkaProducer := new(MockKafkaProducer)
			tt.mockRepoSetup(repo)

			if tt.wantErr == nil {
				kafkaProducer.On("Publish", mock.Anything, mock.MatchedBy(func(e events.TripEvent) bool {
					return e.Type == events.EventTripFinished && e.TotalPrice == wantCost && e.Distance > 0
				})).Return(nil)
			}

			service := rental.NewRentalService(repo, kafkaProducer, TestReservationTTL, TestPriceMin, TestPriceBase)

			_, err := service.EndTrip(context.Background(), TestTripID, tt.callingUserID, 55.753, 37.620)

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.Equal(t, tt.wantErr, err)
				repo.AssertNotCalled(t, "Update")
				kafkaProducer.AssertNotCalled(t, "Publish", mock.Anything, mock.Anything)
			} else {
				require.NoError(t, err)
				kafkaProducer.AssertCalled(t, "Publish", mock.Anything, mock.AnythingOfType("events.TripEvent"))
			}

			repo.AssertExpectations(t)
		})
	}
}
