package rating_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"scooterwebservice/internal/services/rating"
	pb "scooterwebservice/pkg/api/proto/rating"
)

type MockRatingRepo struct {
	mock.Mock
}

func (m *MockRatingRepo) AddRating(ctx context.Context, req *pb.AddRatingRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockRatingRepo) GetScooterRating(ctx context.Context, scooterID string) (*pb.ScooterRatingResponse, error) {
	args := m.Called(ctx, scooterID)
	resp, _ := args.Get(0).(*pb.ScooterRatingResponse)
	return resp, args.Error(1)
}

// --- Тесты AddRating ---

func TestAddRating_Success(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockRatingRepo)
	service := rating.NewRatingService(mockRepo)

	req := &pb.AddRatingRequest{
		ScooterId: "scooter123",
		UserId:    "user123",
		Clean:     4,
		Control:   5,
		Speed:     4,
		Brakes:    5,
	}

	expected := &pb.ScooterRatingResponse{
		ScooterId:    "scooter123",
		TotalRatings: 1,
		Overall:      &pb.OverallRating{Stars: 4, Score: 4.5},
	}

	mockRepo.On("AddRating", ctx, req).Return(nil)
	mockRepo.On("GetScooterRating", ctx, "scooter123").Return(expected, nil)

	resp, err := service.AddRating(ctx, req)

	assert.NoError(t, err)
	assert.Equal(t, expected, resp)
	mockRepo.AssertExpectations(t)
}

func TestAddRating_AddError(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockRatingRepo)
	service := rating.NewRatingService(mockRepo)

	req := &pb.AddRatingRequest{
		ScooterId: "scooter123",
		UserId:    "user123",
		Clean:     4,
		Control:   5,
		Speed:     4,
		Brakes:    5,
	}

	mockRepo.On("AddRating", ctx, req).Return(errors.New("db error"))

	_, err := service.AddRating(ctx, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "db error")
	mockRepo.AssertExpectations(t)
}

func TestAddRating_GetRatingError(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockRatingRepo)
	service := rating.NewRatingService(mockRepo)

	req := &pb.AddRatingRequest{
		ScooterId: "scooter123",
		UserId:    "user123",
		Clean:     4,
		Control:   5,
		Speed:     4,
		Brakes:    5,
	}

	mockRepo.On("AddRating", ctx, req).Return(nil)
	mockRepo.On("GetScooterRating", ctx, "scooter123").Return(nil, errors.New("db get error"))

	_, err := service.AddRating(ctx, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "db get error")
	mockRepo.AssertExpectations(t)
}

func TestAddRating_EmptyIDs(t *testing.T) {
	ctx := context.Background()
	service := rating.NewRatingService(&MockRatingRepo{})

	_, err := service.AddRating(ctx, &pb.AddRatingRequest{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "scooter_id and user_id req")
}

// --- Тесты GetScooterRating ---

func TestGetScooterRating_Success(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockRatingRepo)
	service := rating.NewRatingService(mockRepo)

	expected := &pb.ScooterRatingResponse{
		ScooterId:    "scooter123",
		TotalRatings: 3,
		Overall:      &pb.OverallRating{Stars: 4, Score: 4.3},
	}

	mockRepo.On("GetScooterRating", ctx, "scooter123").Return(expected, nil)

	resp, err := service.GetScooterRating(ctx, &pb.GetScooterRatingRequest{
		ScooterId: "scooter123",
	})

	assert.NoError(t, err)
	assert.Equal(t, expected, resp)
	mockRepo.AssertExpectations(t)
}

func TestGetScooterRating_GetError(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockRatingRepo)
	service := rating.NewRatingService(mockRepo)

	mockRepo.On("GetScooterRating", ctx, "scooter123").Return(nil, errors.New("db get error"))

	_, err := service.GetScooterRating(ctx, &pb.GetScooterRatingRequest{
		ScooterId: "scooter123",
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "db get error")
	mockRepo.AssertExpectations(t)
}

func TestGetScooterRating_EmptyID(t *testing.T) {
	ctx := context.Background()
	service := rating.NewRatingService(&MockRatingRepo{})

	_, err := service.GetScooterRating(ctx, &pb.GetScooterRatingRequest{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "scooter_id req")
}
