package scooter

import (
	"context"
	"fmt"
	"scooterwebservice/internal/services/scooter/models"
)

type ScooterService struct {
	repo models.ScooterRepository
}

func NewScooterService(repo models.ScooterRepository) *ScooterService {
	return &ScooterService{
		repo: repo,
	}
}

func (s *ScooterService) CreateScooter(ctx context.Context, scooter *models.Scooter) error {
	if scooter.Name == "" {
		return fmt.Errorf("scooter's name cannot be empty")
	}

	if scooter.CurrentCharge < 0 || scooter.CurrentCharge > 100 {
		return fmt.Errorf("current charge can only be an integer between 0 and 100")
	}

	if scooter.Latitude < -90 || scooter.Latitude > 90 {
		return fmt.Errorf("latitude can be between -90 and 90")
	}

	if scooter.Longitude < -180 || scooter.Longitude > 180 {
		return fmt.Errorf("longitude can be between -180 and 180")
	}

	if err := s.repo.Create(ctx, scooter); err != nil {
		return fmt.Errorf("CreateScooter err: %w", err)
	}

	return nil
}

func (s *ScooterService) GetScooter(ctx context.Context, id string) (*models.Scooter, error) {
	if id == "" {
		return nil, fmt.Errorf("id cannot be empty")
	}

	scooter, err := s.repo.Get(ctx, id)

	if err != nil {
		return nil, fmt.Errorf("GetScooter err: %w", err)
	}

	return scooter, nil
}

func (s *ScooterService) GetAllAvailableScooters(ctx context.Context) ([]*models.Scooter, error) {
	scooters, err := s.repo.GetAllAvailable(ctx)

	if err != nil {
		return nil, fmt.Errorf("GetAllAvailable err: %w", err)
	}

	return scooters, nil
}

func (s *ScooterService) UpdateScooter(ctx context.Context, scooter *models.Scooter) error {
	if scooter.ID == "" {
		return fmt.Errorf("id cannot be empty")
	}

	if err := s.repo.Update(ctx, scooter); err != nil {
		return fmt.Errorf("UpdateScooter err: %w", err)
	}

	return nil
}

func (s *ScooterService) DeleteScooter(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id cannot be empty")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("DeleteScooter err: %w", err)
	}

	return nil
}

func (s *ScooterService) UpdateScooterStatus(ctx context.Context, id, status string) error {
	if id == "" {
		return fmt.Errorf("id cannot be empty")
	}

	if status == "" {
		return fmt.Errorf("status cannot be empty")
	}

	if err := s.repo.UpdateStatus(ctx, id, status); err != nil {
		return fmt.Errorf("UpdateScooterStatus err: %w", err)
	}

	return nil
}

func (s *ScooterService) UpdateScooterLocation(ctx context.Context, id string, latitude, longitude float64) error {
	if id == "" {
		return fmt.Errorf("id cannot be empty")
	}

	if latitude < -90 || latitude > 90 {
		return fmt.Errorf("latitude can be between -90 and 90")
	}

	if longitude < -180 || longitude > 180 {
		return fmt.Errorf("longitude can be between -180 and 180")
	}

	if err := s.repo.UpdateLocation(ctx, id, latitude, longitude); err != nil {
		return fmt.Errorf("UpdateScooterStatus err: %w", err)
	}

	return nil
}
