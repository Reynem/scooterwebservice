package scooter_test

import (
	"context"
	"scooterwebservice/internal/services/scooter"
	"scooterwebservice/internal/services/scooter/models"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// --- Mock ---

type MockScooterRepo struct {
	mock.Mock
}

func (m *MockScooterRepo) Create(ctx context.Context, scooter *models.Scooter) error {
	args := m.Called(ctx, scooter)
	return args.Error(0)
}

func (m *MockScooterRepo) Get(ctx context.Context, id string) (*models.Scooter, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*models.Scooter), args.Error(1)
}

func (m *MockScooterRepo) GetAllAvailable(ctx context.Context) ([]*models.Scooter, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.Scooter), args.Error(1)
}

func (m *MockScooterRepo) Update(ctx context.Context, scooter *models.Scooter) error {
	args := m.Called(ctx, scooter)
	return args.Error(0)
}

func (m *MockScooterRepo) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockScooterRepo) UpdateStatus(ctx context.Context, id, status string) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *MockScooterRepo) UpdateLocation(ctx context.Context, id string, lat, lon float64) error {
	args := m.Called(ctx, id, lat, lon)
	return args.Error(0)
}

// --- Tests ---

func TestScooterService_CreateScooter(t *testing.T) {
	validScooter := &models.Scooter{
		ID:            "s1",
		Name:          "Xiaomi",
		CurrentCharge: 80,
		Latitude:      55.75,
		Longitude:     37.61,
	}

	tests := []struct {
		name        string
		scooter     *models.Scooter
		mockSetup   func(*MockScooterRepo)
		wantErr     bool
		errContains string
	}{
		{
			name:    "success",
			scooter: validScooter,
			mockSetup: func(m *MockScooterRepo) {
				m.On("Create", mock.Anything, validScooter).
					Return(nil)
			},
			wantErr: false,
		},
		{
			name:        "empty name",
			scooter:     &models.Scooter{},
			mockSetup:   func(m *MockScooterRepo) {},
			wantErr:     true,
			errContains: "name cannot be empty",
		},
		{
			name: "invalid charge",
			scooter: &models.Scooter{
				Name:          "Scooter",
				CurrentCharge: 150,
			},
			mockSetup:   func(m *MockScooterRepo) {},
			wantErr:     true,
			errContains: "current charge",
		},
		{
			name:    "repository error",
			scooter: validScooter,
			mockSetup: func(m *MockScooterRepo) {
				m.On("Create", mock.Anything, validScooter).
					Return(assert.AnError)
			},
			wantErr:     true,
			errContains: "CreateScooter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(MockScooterRepo)
			tt.mockSetup(repo)

			service := scooter.NewScooterService(repo)

			err := service.CreateScooter(context.Background(), tt.scooter)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				require.NoError(t, err)
			}

			repo.AssertExpectations(t)
		})
	}
}

func TestScooterService_GetScooter(t *testing.T) {
	s := &models.Scooter{ID: "s1", Name: "Ninebot"}

	tests := []struct {
		name        string
		id          string
		mockSetup   func(*MockScooterRepo)
		wantErr     bool
		errContains string
	}{
		{
			name: "success",
			id:   "s1",
			mockSetup: func(m *MockScooterRepo) {
				m.On("Get", mock.Anything, "s1").
					Return(s, nil)
			},
			wantErr: false,
		},
		{
			name:        "empty id",
			id:          "",
			mockSetup:   func(m *MockScooterRepo) {},
			wantErr:     true,
			errContains: "id cannot be empty",
		},
		{
			name: "repo error",
			id:   "s1",
			mockSetup: func(m *MockScooterRepo) {
				m.On("Get", mock.Anything, "s1").
					Return((*models.Scooter)(nil), assert.AnError)
			},
			wantErr:     true,
			errContains: "GetScooter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(MockScooterRepo)
			tt.mockSetup(repo)

			service := scooter.NewScooterService(repo)

			_, err := service.GetScooter(context.Background(), tt.id)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				require.NoError(t, err)
			}

			repo.AssertExpectations(t)
		})
	}
}

func TestScooterService_UpdateScooter(t *testing.T) {
	s := &models.Scooter{ID: "s1", Name: "Updated"}

	tests := []struct {
		name        string
		scooter     *models.Scooter
		mockSetup   func(*MockScooterRepo)
		wantErr     bool
		errContains string
	}{
		{
			name:    "success",
			scooter: s,
			mockSetup: func(m *MockScooterRepo) {
				m.On("Update", mock.Anything, s).
					Return(nil)
			},
			wantErr: false,
		},
		{
			name:        "empty id",
			scooter:     &models.Scooter{},
			mockSetup:   func(m *MockScooterRepo) {},
			wantErr:     true,
			errContains: "id cannot be empty",
		},
		{
			name:    "repo error",
			scooter: s,
			mockSetup: func(m *MockScooterRepo) {
				m.On("Update", mock.Anything, s).
					Return(assert.AnError)
			},
			wantErr:     true,
			errContains: "UpdateScooter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(MockScooterRepo)
			tt.mockSetup(repo)

			service := scooter.NewScooterService(repo)

			err := service.UpdateScooter(context.Background(), tt.scooter)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				require.NoError(t, err)
			}

			repo.AssertExpectations(t)
		})
	}
}

func TestScooterService_GetAllAvailableScooters(t *testing.T) {
	scooters := []*models.Scooter{
		{ID: "s1", Name: "Scooter 1"},
		{ID: "s2", Name: "Scooter 2"},
	}

	tests := []struct {
		name        string
		mockSetup   func(*MockScooterRepo)
		want        []*models.Scooter
		wantErr     bool
		errContains string
	}{
		{
			name: "success",
			mockSetup: func(m *MockScooterRepo) {
				m.On("GetAllAvailable", mock.Anything).
					Return(scooters, nil)
			},
			want:    scooters,
			wantErr: false,
		},
		{
			name: "repo error",
			mockSetup: func(m *MockScooterRepo) {
				m.On("GetAllAvailable", mock.Anything).
					Return([]*models.Scooter(nil), assert.AnError)
			},
			wantErr:     true,
			errContains: "GetAllAvailable err",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(MockScooterRepo)
			tt.mockSetup(repo)

			service := scooter.NewScooterService(repo)

			got, err := service.GetAllAvailableScooters(context.Background())

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}

			repo.AssertExpectations(t)
		})
	}
}

func TestScooterService_DeleteScooter(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		mockSetup   func(*MockScooterRepo)
		wantErr     bool
		errContains string
	}{
		{
			name: "success",
			id:   "s1",
			mockSetup: func(m *MockScooterRepo) {
				m.On("Delete", mock.Anything, "s1").
					Return(nil)
			},
			wantErr: false,
		},
		{
			name:        "empty id",
			id:          "",
			mockSetup:   func(m *MockScooterRepo) {},
			wantErr:     true,
			errContains: "id cannot be empty",
		},
		{
			name: "repo error",
			id:   "s1",
			mockSetup: func(m *MockScooterRepo) {
				m.On("Delete", mock.Anything, "s1").
					Return(assert.AnError)
			},
			wantErr:     true,
			errContains: "DeleteScooter err",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(MockScooterRepo)
			tt.mockSetup(repo)

			service := scooter.NewScooterService(repo)

			err := service.DeleteScooter(context.Background(), tt.id)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				require.NoError(t, err)
			}

			repo.AssertExpectations(t)
		})
	}
}

func TestScooterService_UpdateScooterStatus(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		status      string
		mockSetup   func(*MockScooterRepo)
		wantErr     bool
		errContains string
	}{
		{
			name:   "success",
			id:     "s1",
			status: "available",
			mockSetup: func(m *MockScooterRepo) {
				m.On("UpdateStatus", mock.Anything, "s1", "available").
					Return(nil)
			},
			wantErr: false,
		},
		{
			name:        "empty id",
			id:          "",
			status:      "available",
			mockSetup:   func(m *MockScooterRepo) {},
			wantErr:     true,
			errContains: "id cannot be empty",
		},
		{
			name:        "empty status",
			id:          "s1",
			status:      "",
			mockSetup:   func(m *MockScooterRepo) {},
			wantErr:     true,
			errContains: "status cannot be empty",
		},
		{
			name:   "repo error",
			id:     "s1",
			status: "available",
			mockSetup: func(m *MockScooterRepo) {
				m.On("UpdateStatus", mock.Anything, "s1", "available").
					Return(assert.AnError)
			},
			wantErr:     true,
			errContains: "UpdateScooterStatus",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(MockScooterRepo)
			tt.mockSetup(repo)

			service := scooter.NewScooterService(repo)

			err := service.UpdateScooterStatus(
				context.Background(),
				tt.id,
				tt.status,
			)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				require.NoError(t, err)
			}

			repo.AssertExpectations(t)
		})
	}
}

func TestScooterService_UpdateScooterLocation(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		lat         float64
		lon         float64
		mockSetup   func(*MockScooterRepo)
		wantErr     bool
		errContains string
	}{
		{
			name: "success",
			id:   "s1",
			lat:  55.75,
			lon:  37.61,
			mockSetup: func(m *MockScooterRepo) {
				m.On("UpdateLocation", mock.Anything, "s1", 55.75, 37.61).
					Return(nil)
			},
			wantErr: false,
		},
		{
			name:        "empty id",
			id:          "",
			mockSetup:   func(m *MockScooterRepo) {},
			wantErr:     true,
			errContains: "id cannot be empty",
		},
		{
			name:        "invalid latitude",
			id:          "s1",
			lat:         200,
			lon:         10,
			mockSetup:   func(m *MockScooterRepo) {},
			wantErr:     true,
			errContains: "latitude",
		},
		{
			name:        "invalid longitude",
			id:          "s1",
			lat:         10,
			lon:         200,
			mockSetup:   func(m *MockScooterRepo) {},
			wantErr:     true,
			errContains: "longitude",
		},
		{
			name: "repo error",
			id:   "s1",
			lat:  10,
			lon:  10,
			mockSetup: func(m *MockScooterRepo) {
				m.On("UpdateLocation", mock.Anything, "s1", 10.0, 10.0).
					Return(assert.AnError)
			},
			wantErr:     true,
			errContains: "UpdateScooterStatus",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(MockScooterRepo)
			tt.mockSetup(repo)

			service := scooter.NewScooterService(repo)

			err := service.UpdateScooterLocation(
				context.Background(),
				tt.id,
				tt.lat,
				tt.lon,
			)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				require.NoError(t, err)
			}

			repo.AssertExpectations(t)
		})
	}
}
