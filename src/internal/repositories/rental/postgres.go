package rental

import (
	"context"
	"errors"
	"time"

	"scooterwebservice/internal/services/rental/models"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresTripRepository struct {
	db      *pgxpool.Pool
	builder squirrel.StatementBuilderType
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresTripRepository {
	return &PostgresTripRepository{
		db:      db,
		builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func (r *PostgresTripRepository) CreateAtomic(ctx context.Context, trip *models.Trip) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	userCheckQuery, args, err := r.builder.Select("count(*)").
		From("trips").
		Where(squirrel.Eq{
			"user_id": trip.UserID,
			"status":  []models.TripStatus{models.TripStatusReserved, models.TripStatusActive},
		}).ToSql()

	if err != nil {
		return err
	}

	var userCount int
	if err := tx.QueryRow(ctx, userCheckQuery, args...).Scan(&userCount); err != nil {
		return err
	}

	if userCount > 0 {
		return models.ErrUserHasActiveTrip
	}

	scooterCheckQuery, args, err := r.builder.Select("count(*)").
		From("trips").
		Where(squirrel.Eq{
			"scooter_id": trip.ScooterID,
			"status":     []models.TripStatus{models.TripStatusReserved, models.TripStatusActive},
		}).ToSql()

	if err != nil {
		return err
	}

	var scooterCount int
	if err := tx.QueryRow(ctx, scooterCheckQuery, args...).Scan(&scooterCount); err != nil {
		return err
	}
	if scooterCount > 0 {
		return models.ErrScooterNotAvailable
	}

	insertQuery, args, err := r.builder.Insert("trips").
		Columns(
			"id", "user_id", "scooter_id", "status",
			"reserved_at", "expires_at", "created_at", "updated_at",
			"start_latitude", "start_longitude", "total_distance", "total_cost",
		).
		Values(
			trip.ID, trip.UserID, trip.ScooterID, trip.Status,
			trip.ReservedAt, trip.ExpiresAt, time.Now(), time.Now(),
			0.0, 0.0, 0.0, 0.0,
		).ToSql()

	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, insertQuery, args...); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PostgresTripRepository) Update(ctx context.Context, trip *models.Trip) error {
	query, args, err := r.builder.Update("trips").
		Set("status", trip.Status).
		Set("updated_at", time.Now()).
		Set("started_at", trip.StartedAt).
		Set("ended_at", trip.EndedAt).
		Set("start_latitude", trip.StartLatitude).
		Set("start_longitude", trip.StartLongitude).
		Set("end_latitude", trip.EndLatitude).
		Set("end_longitude", trip.EndLongitude).
		Set("total_distance", trip.TotalDistance).
		Set("total_cost", trip.TotalCost).
		Where(squirrel.Eq{"id": trip.ID}).
		ToSql()

	if err != nil {
		return err
	}

	commandTag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return models.ErrTripNotFound
	}

	return nil
}

func (r *PostgresTripRepository) GetByID(ctx context.Context, id string) (*models.Trip, error) {
	query, args, err := r.buildSelect().Where(squirrel.Eq{"id": id}).ToSql()
	if err != nil {
		return nil, err
	}

	row := r.db.QueryRow(ctx, query, args...)
	return r.scanTrip(row)
}

func (r *PostgresTripRepository) GetActiveByUser(ctx context.Context, userID string) (*models.Trip, error) {
	query, args, err := r.buildSelect().
		Where(squirrel.Eq{
			"user_id": userID,
			"status":  []models.TripStatus{models.TripStatusReserved, models.TripStatusActive},
		}).
		Limit(1).
		ToSql()

	if err != nil {
		return nil, err
	}

	row := r.db.QueryRow(ctx, query, args...)
	return r.scanTrip(row)
}

func (r *PostgresTripRepository) GetHistoryByUser(ctx context.Context, userID string, limit, offset int) ([]*models.Trip, int, error) {
	query, args, err := r.buildSelect().
		Where(squirrel.Eq{"user_id": userID}).
		OrderBy("created_at DESC").
		Limit(uint64(limit)).
		Offset(uint64(offset)).
		ToSql()

	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var trips []*models.Trip
	for rows.Next() {
		trip, err := r.scanTrip(rows)
		if err != nil {
			return nil, 0, err
		}
		trips = append(trips, trip)
	}

	countQuery, countArgs, err := r.builder.Select("count(*)").
		From("trips").
		Where(squirrel.Eq{"user_id": userID}).
		ToSql()

	if err != nil {
		return nil, 0, err
	}

	var total int
	if err := r.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	return trips, total, nil
}

// --- helpers ---

func (r *PostgresTripRepository) buildSelect() squirrel.SelectBuilder {
	return r.builder.Select(
		"id", "user_id", "scooter_id", "status",
		"reserved_at", "expires_at", "started_at", "ended_at",
		"start_latitude", "start_longitude", "end_latitude", "end_longitude",
		"total_distance", "total_cost", "created_at", "updated_at",
	).From("trips")
}

func (r *PostgresTripRepository) scanTrip(row pgx.Row) (*models.Trip, error) {
	var t models.Trip
	err := row.Scan(
		&t.ID, &t.UserID, &t.ScooterID, &t.Status,
		&t.ReservedAt, &t.ExpiresAt, &t.StartedAt, &t.EndedAt,
		&t.StartLatitude, &t.StartLongitude, &t.EndLatitude, &t.EndLongitude,
		&t.TotalDistance, &t.TotalCost, &t.CreatedAt, &t.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrTripNotFound
	}
	if err != nil {
		return nil, err
	}

	return &t, nil
}
