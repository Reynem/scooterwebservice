package scooter

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrScooterNotFound = errors.New("scooter not found")
)

type Repository interface {
	Create(ctx context.Context, scooter *Scooter) error
	Get(ctx context.Context, id string) (*Scooter, error)
	GetAllAvailable(ctx context.Context) ([]*Scooter, error)
	Update(ctx context.Context, scooter *Scooter) error
	Delete(ctx context.Context, id string) error
	UpdateStatus(ctx context.Context, id, status string) error
	UpdateLocation(ctx context.Context, id string, latitude, longitude float64) error
}

type ScooterRepository struct {
	db *pgxpool.Pool
}

func NewScooterRepository(db *pgxpool.Pool) *ScooterRepository {
	return &ScooterRepository{
		db: db,
	}
}

// Создаём самокат
func (r *ScooterRepository) Create(ctx context.Context, scooter *Scooter) error {
	if scooter.ID == "" {
		scooter.ID = uuid.New().String()
	}

	query := `
		INSERT INTO scooters (id, name, current_charge, latitude, longitude, status)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.Exec(ctx, query, scooter.ID, scooter.Name, scooter.CurrentCharge,
		scooter.Latitude, scooter.Longitude, scooter.Status)

	if err != nil {
		return fmt.Errorf("failed to create scooter: %w", err)
	}

	return nil
}

// Получаем самокат
func (r *ScooterRepository) Get(ctx context.Context, id string) (*Scooter, error) {
	query := `
		SELECT id, name, current_charge, latitude, longitude, status, created_at, updated_at
		FROM scooters WHERE id = $1
	`

	var scooter Scooter
	err := r.db.QueryRow(ctx, query, id).Scan(&scooter.ID, &scooter.Name,
		&scooter.CurrentCharge, &scooter.Latitude, &scooter.Longitude, &scooter.Status,
		&scooter.CreatedAt, &scooter.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrScooterNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get scooter: %w", err)
	}

	return &scooter, nil
}

// Получаем все доступные самокаты
func (r *ScooterRepository) GetAllAvailable(ctx context.Context) ([]*Scooter, error) {
	query := `
		SELECT id, name, current_charge, latitude, longitude, status, created_at, updated_at
		FROM scooters WHERE status = $1
	`

	rows, err := r.db.Query(ctx, query, StatusAvailable)
	if err != nil {
		return nil, fmt.Errorf("failed to get all available scooter rows: %w", err)
	}
	defer rows.Close()

	var scooters []*Scooter
	for rows.Next() {
		var scooter Scooter
		err := rows.Scan(&scooter.ID, &scooter.Name, &scooter.CurrentCharge,
			&scooter.Latitude, &scooter.Longitude, &scooter.Status,
			&scooter.CreatedAt, &scooter.UpdatedAt)

		if err != nil {
			return nil, fmt.Errorf("failed to get one scooter from rows: %w", err)
		}

		scooters = append(scooters, &scooter)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("failed to get all available scooter rows: %w", rows.Err())
	}

	return scooters, nil
}

// Обновляем данные самоката
func (r *ScooterRepository) Update(ctx context.Context, scooter *Scooter) error {
	query := `
		UPDATE scooters
		SET name = $1, current_charge = $2, latitude = $3, longitude = $4, status = $5, updated_at = NOW()
		WHERE id = $6
	`

	res, err := r.db.Exec(ctx, query,
		scooter.Name, scooter.CurrentCharge, scooter.Latitude, scooter.Longitude,
		scooter.Status, scooter.ID)

	if err != nil {
		return fmt.Errorf("failed to update scooter: %w", err)
	}

	if res.RowsAffected() == 0 {
		return ErrScooterNotFound
	}

	return nil
}

// Удаляем самокат
func (r *ScooterRepository) Delete(ctx context.Context, id string) error {
	query := `
		DELETE FROM scooters WHERE id = $1
	`

	res, err := r.db.Exec(ctx, query, id)

	if err != nil {
		return fmt.Errorf("failed to delete scooter: %w", err)
	}

	if res.RowsAffected() == 0 {
		return ErrScooterNotFound
	}

	return nil
}

// Обновляем статус самоката
func (r *ScooterRepository) UpdateStatus(ctx context.Context, id, status string) error {
	query := `
		UPDATE scooters
		SET status = $1, updated_at = NOW()
		WHERE id = $2
	`

	res, err := r.db.Exec(ctx, query, status, id)

	if err != nil {
		return fmt.Errorf("failed to update status scooter: %w", err)
	}

	if res.RowsAffected() == 0 {
		return ErrScooterNotFound
	}

	return nil
}

// Обновляем локацию самоката
func (r *ScooterRepository) UpdateLocation(ctx context.Context, id string, latitude, longitude float64) error {
	query := `
		UPDATE scooters
		SET latitude = $1, longitude = $2, updated_at = NOW()
		WHERE id = $3
	`

	res, err := r.db.Exec(ctx, query, latitude, longitude, id)

	if err != nil {
		return fmt.Errorf("failed to update location scooter: %w", err)
	}

	if res.RowsAffected() == 0 {
		return ErrScooterNotFound
	}

	return nil
}
