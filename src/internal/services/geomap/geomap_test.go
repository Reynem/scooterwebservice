package geomap_test

import (
	"context"
	"scooterwebservice/internal/services/geomap"
	"scooterwebservice/internal/services/geomap/models"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockScooterClient struct {
	mock.Mock
}

func (m *MockScooterClient) GetAllAvailableScooters(ctx context.Context) ([]models.ScooterInfo, error) {
	args := m.Called(ctx)
	return args.Get(0).([]models.ScooterInfo), args.Error(1)
}
func (m *MockScooterClient) GetScooter(ctx context.Context, scooterID string) (models.ScooterInfo, error) {
	args := m.Called(ctx, scooterID)
	return args.Get(0).(models.ScooterInfo), args.Error(1)
}

type MockRatingClient struct {
	mock.Mock
}

func (m *MockRatingClient) GetScooterRating(ctx context.Context, scooterID string) (models.ScooterRating, error) {
	args := m.Called(ctx, scooterID)
	return args.Get(0).(models.ScooterRating), args.Error(1)
}

type MockCache struct {
	mock.Mock
}

func (m *MockCache) GeoAdd(ctx context.Context, key string, lon, lat float64, member string) error {
	return m.Called(ctx, key, lon, lat, member).Error(0)
}

func (m *MockCache) GeoRemove(ctx context.Context, key, member string) error {
	return m.Called(ctx, key, member).Error(0)
}

func (m *MockCache) SetJSON(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return m.Called(ctx, key, value, ttl).Error(0)
}

func (m *MockCache) GetJSON(ctx context.Context, key string, dest interface{}) error {
	return m.Called(ctx, key, dest).Error(0)
}

func (m *MockCache) Delete(ctx context.Context, key string) error {
	return m.Called(ctx, key).Error(0)
}

func (m *MockCache) GeoRadius(ctx context.Context, key string, lon, lat, radius float64) ([]string, error) {
	args := m.Called(ctx, key, lon, lat, radius)
	return args.Get(0).([]string), args.Error(1)
}

func TestGeoMapService_HandleRatingEvent(t *testing.T) {
	ctx := context.Background()
	mockScooter := new(MockScooterClient)
	mockRating := new(MockRatingClient)
	mockCache := new(MockCache)
	service, err := geomap.NewGeoMapService(context.Background(), mockScooter, mockRating, mockCache, 5*time.Second, true)
	require.NoError(t, err)

	tests := []struct {
		name       string
		event      models.RatingEvent
		setupMocks func()
		wantErr    bool
	}{
		{
			name:  "update rating",
			event: models.RatingEvent{ScooterID: "scooter-1"},
			setupMocks: func() {
				mockCache.On("GetJSON", ctx, "scooter_info:scooter-1", mock.Anything).Return(nil)
				mockRating.On("GetScooterRating", ctx, "scooter-1").
					Return(models.ScooterRating{TotalRatings: 10}, nil)
				mockCache.On("SetJSON", ctx, "scooter_info:scooter-1", mock.Anything, 5*time.Second).Return(nil)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()
			err := service.HandleRatingEvent(ctx, tt.event)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			mockRating.AssertExpectations(t)
			mockCache.AssertExpectations(t)
		})
	}
}

func TestGeoMapService_GetAllAvailableInRadius(t *testing.T) {
	ctx := context.Background()
	mockScooter := new(MockScooterClient)
	mockRating := new(MockRatingClient)
	mockCache := new(MockCache)
	service, err := geomap.NewGeoMapService(context.Background(), mockScooter, mockRating, mockCache, 5*time.Second, true)
	require.NoError(t, err)

	tests := []struct {
		name       string
		lat        float64
		lon        float64
		radius     float64
		setupMocks func()
		wantLen    int
		wantErr    bool
	}{
		{
			name:   "one scooter in radius",
			lat:    10,
			lon:    20,
			radius: 5,
			setupMocks: func() {
				mockCache.On("GeoRadius", ctx, "scooters_geo", 20.0, 10.0, 5.0).
					Return([]string{"scooter-1"}, nil)
				mockCache.On("GetJSON", ctx, "scooter_info:scooter-1", mock.Anything).Return(nil)
			},
			wantLen: 1,
			wantErr: false,
		},
		{
			name:   "no scooters",
			lat:    0,
			lon:    0,
			radius: 5,
			setupMocks: func() {
				mockCache.On("GeoRadius", ctx, "scooters_geo", 0.0, 0.0, 5.0).
					Return([]string{}, nil)
			},
			wantLen: 0,
			wantErr: false,
		},
		{
			name:   "negative radius",
			lat:    0,
			lon:    0,
			radius: -1,
			setupMocks: func() {
			},
			wantLen: 0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()
			result, err := service.GetAllAvailableInRadius(ctx, tt.lat, tt.lon, tt.radius)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Len(t, result, tt.wantLen)
			}
			mockCache.AssertExpectations(t)
		})
	}
}
