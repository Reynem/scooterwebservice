package rating_test

import (
	"context"
	"scooterwebservice/internal/services/rating"
	"scooterwebservice/internal/services/rating/models"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockRatingRepo struct {
	mock.Mock
}

func (m *MockRatingRepo) SaveRating(ctx context.Context, event models.KafkaEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockRatingRepo) GetScooterRating(ctx context.Context, scooterID string) (models.ScooterRating, error) {
	args := m.Called(ctx, scooterID)
	return args.Get(0).(models.ScooterRating), args.Error(1)
}

func TestService_ProcessEvent(t *testing.T) {
	tests := []struct {
		name        string
		event       models.KafkaEvent
		mockSetup   func(*MockRatingRepo)
		wantErr     bool
		errContains string
	}{
		{
			name: "valid event",
			event: models.KafkaEvent{
				ScooterID: "scooter-123",
				UserID:    "user-456",
				Clean:     4,
				Control:   5,
				Speed:     3,
				Brakes:    4,
				TripID:    "trip-789",
				Timestamp: time.Now(),
			},
			mockSetup: func(m *MockRatingRepo) {
				m.On("SaveRating", mock.Anything, mock.Anything).
					Return(nil)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRatingRepo)
			tt.mockSetup(mockRepo)

			service := rating.NewRatingService(mockRepo)

			err := service.ProcessEvent(context.Background(), tt.event)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				require.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
