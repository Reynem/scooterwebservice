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

func (m *MockRatingRepo) GetScooterStats(ctx context.Context, scooterID string) (models.RatingStats, error) {
	args := m.Called(ctx, scooterID)
	return args.Get(0).(models.RatingStats), args.Error(1)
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
func TestRatingService_GetScooterRating(t *testing.T) {
	tests := []struct {
		name        string
		scooterID   string
		mockSetup   func(*MockRatingRepo)
		want        models.ScooterRating
		wantErr     bool
		errContains string
	}{
		{
			name:      "success",
			scooterID: "scooter-123",
			mockSetup: func(m *MockRatingRepo) {
				m.On("GetScooterStats", mock.Anything, "scooter-123").
					Return(models.RatingStats{
						TotalRatings: 5,
						AvgClean:     4.0,
						AvgControl:   5.0,
						AvgSpeed:     3.0,
						AvgBrakes:    4.8,
						AvgOverall:   4.2,
					}, nil)
			},
			want: models.ScooterRating{
				ScooterID:    "scooter-123",
				TotalRatings: 5,
				Overall: models.OverallRating{
					Stars: 4,
					Score: 4.2,
				},
				Categories: []models.Category{
					{Name: rating.NameClean, Key: rating.KeyClean, Stars: 4, Score: 4.0},
					{Name: rating.NameControl, Key: rating.KeyControl, Stars: 5, Score: 5.0},
					{Name: rating.NameSpeed, Key: rating.KeySpeed, Stars: 3, Score: 3.0},
					{Name: rating.NameBrakes, Key: rating.KeyBrakes, Stars: 5, Score: 4.8},
				},
			},
			wantErr: false,
		},
		{
			name:        "empty scooter id",
			scooterID:   "",
			mockSetup:   func(m *MockRatingRepo) {},
			wantErr:     true,
			errContains: "scooter_id is required",
		},
		{
			name:      "repository error",
			scooterID: "scooter-123",
			mockSetup: func(m *MockRatingRepo) {
				m.On("GetScooterStats", mock.Anything, "scooter-123").
					Return(models.RatingStats{}, assert.AnError)
			},
			wantErr:     true,
			errContains: "failed to get scooter rating",
		},
		{
			name:      "no ratings yet",
			scooterID: "scooter-999",
			mockSetup: func(m *MockRatingRepo) {
				m.On("GetScooterStats", mock.Anything, "scooter-999").
					Return(models.RatingStats{}, nil)
			},
			want: models.ScooterRating{
				ScooterID:    "scooter-999",
				TotalRatings: 0,
				Overall: models.OverallRating{
					Stars: 0,
					Score: 0,
				},
				Categories: []models.Category{
					{Name: rating.NameClean, Key: rating.KeyClean, Stars: 0, Score: 0},
					{Name: rating.NameControl, Key: rating.KeyControl, Stars: 0, Score: 0},
					{Name: rating.NameSpeed, Key: rating.KeySpeed, Stars: 0, Score: 0},
					{Name: rating.NameBrakes, Key: rating.KeyBrakes, Stars: 0, Score: 0},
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

			got, err := service.GetScooterRating(context.Background(), tt.scooterID)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
