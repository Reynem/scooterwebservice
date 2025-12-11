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
		{
			name: "missing scooter_id",
			event: models.KafkaEvent{
				UserID:    "user-456",
				Clean:     4,
				Control:   5,
				Speed:     3,
				Brakes:    4,
				Timestamp: time.Now(),
			},
			mockSetup:   func(m *MockRatingRepo) {},
			wantErr:     true,
			errContains: "scooter_id and user_id are required",
		},
		{
			name: "missing user_id",
			event: models.KafkaEvent{
				ScooterID: "scooter-123",
				Clean:     4,
				Control:   5,
				Speed:     3,
				Brakes:    4,
				Timestamp: time.Now(),
			},
			mockSetup:   func(m *MockRatingRepo) {},
			wantErr:     true,
			errContains: "scooter_id and user_id are required",
		},
		{
			name: "rating too low",
			event: models.KafkaEvent{
				ScooterID: "scooter-123",
				UserID:    "user-456",
				Clean:     0,
				Control:   5,
				Speed:     3,
				Brakes:    4,
				Timestamp: time.Now(),
			},
			mockSetup:   func(m *MockRatingRepo) {},
			wantErr:     true,
			errContains: "invalid rating",
		},
		{
			name: "rating too high",
			event: models.KafkaEvent{
				ScooterID: "scooter-123",
				UserID:    "user-456",
				Clean:     6,
				Control:   5,
				Speed:     3,
				Brakes:    4,
				Timestamp: time.Now(),
			},
			mockSetup:   func(m *MockRatingRepo) {},
			wantErr:     true,
			errContains: "invalid rating",
		},
		{
			name: "repository error",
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
					Return(assert.AnError)
			},
			wantErr:     true,
			errContains: "save rating",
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

func TestService_GetScooterRating(t *testing.T) {
	validRating := models.ScooterRating{
		ScooterID:    "scooter-123",
		TotalRatings: 5,
		Overall: models.OverallRating{
			Stars: 4,
			Score: 4.2,
		},
		Categories: []models.Category{
			{Name: "Чистота", Key: "clean", Stars: 4, Score: 4.0},
			{Name: "Управляемость", Key: "control", Stars: 5, Score: 5.0},
			{Name: "Скорость", Key: "speed", Stars: 3, Score: 3.0},
			{Name: "Тормоза", Key: "brakes", Stars: 4, Score: 4.8},
		},
	}

	tests := []struct {
		name        string
		scooterID   string
		mockSetup   func(*MockRatingRepo)
		wantRating  models.ScooterRating
		wantErr     bool
		errContains string
	}{
		{
			name:      "success",
			scooterID: "scooter-123",
			mockSetup: func(m *MockRatingRepo) {
				m.On("GetScooterRating", mock.Anything, "scooter-123").
					Return(validRating, nil)
			},
			wantRating: validRating,
			wantErr:    false,
		},
		{
			name:        "empty scooter_id",
			scooterID:   "",
			mockSetup:   func(m *MockRatingRepo) {},
			wantErr:     true,
			errContains: "scooter_id is required",
		},
		{
			name:      "repository error",
			scooterID: "scooter-123",
			mockSetup: func(m *MockRatingRepo) {
				m.On("GetScooterRating", mock.Anything, "scooter-123").
					Return(models.ScooterRating{}, assert.AnError)
			},
			wantErr:     true,
			errContains: "failed to get",
		},
		{
			name:      "scooter not found",
			scooterID: "scooter-999",
			mockSetup: func(m *MockRatingRepo) {
				emptyRating := models.ScooterRating{
					ScooterID:    "scooter-999",
					TotalRatings: 0,
					Overall:      models.OverallRating{Stars: 0, Score: 0},
					Categories: []models.Category{
						{Name: "Чистота", Key: "clean", Stars: 0, Score: 0},
						{Name: "Управляемость", Key: "control", Stars: 0, Score: 0},
						{Name: "Скорость", Key: "speed", Stars: 0, Score: 0},
						{Name: "Тормоза", Key: "brakes", Stars: 0, Score: 0},
					},
				}
				m.On("GetScooterRating", mock.Anything, "scooter-999").
					Return(emptyRating, nil)
			},
			wantRating: models.ScooterRating{
				ScooterID:    "scooter-999",
				TotalRatings: 0,
				Overall:      models.OverallRating{Stars: 0, Score: 0},
				Categories: []models.Category{
					{Name: "Чистота", Key: "clean", Stars: 0, Score: 0},
					{Name: "Управляемость", Key: "control", Stars: 0, Score: 0},
					{Name: "Скорость", Key: "speed", Stars: 0, Score: 0},
					{Name: "Тормоза", Key: "brakes", Stars: 0, Score: 0},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockRatingRepo)
			tt.mockSetup(mockRepo)

			service := rating.NewRatingService(mockRepo)

			gotRating, err := service.GetScooterRating(context.Background(), tt.scooterID)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantRating, gotRating)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
