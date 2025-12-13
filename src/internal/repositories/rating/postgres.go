package rating

import (
	"context"
	"scooterwebservice/internal/services/rating/models"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	GetScooterRatingSQL = `
		SELECT 
			COUNT(*) as total_ratings,
			ROUND(AVG(clean)::numeric, 1) as avg_clean,
			ROUND(AVG(control)::numeric, 1) as avg_control,
			ROUND(AVG(speed)::numeric, 1) as avg_speed,
			ROUND(AVG(brakes)::numeric, 1) as avg_brakes,
			ROUND(AVG((clean + control + speed + brakes) / 4.0)::numeric, 1) as avg_overall
		FROM ratings
		WHERE scooter_id = $1 AND valid_until > $2
		GROUP BY scooter_id
	`
)

const Day = 24

type PostgresRatingRepository struct {
	db      *pgxpool.Pool
	builder squirrel.StatementBuilderType
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRatingRepository {
	return &PostgresRatingRepository{
		db:      db,
		builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func (r *PostgresRatingRepository) SaveRating(ctx context.Context, event models.KafkaEvent) error {
	query, args, err := r.builder.
		Insert("ratings").
		Columns("id", "scooter_id", "user_id", "clean", "control", "speed", "brakes", "trip_id", "created_at", "valid_until").
		Values(
			uuid.New().String(),
			event.ScooterID,
			event.UserID,
			event.Clean,
			event.Control,
			event.Speed,
			event.Brakes,
			event.TripID,
			event.Timestamp,
			event.Timestamp.Add(Day*time.Hour),
		).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.db.Exec(ctx, query, args...)

	return err
}

func (r *PostgresRatingRepository) GetScooterStats(ctx context.Context, scooterID string) (models.RatingStats, error) {
	var stats models.RatingStats

	err := r.db.QueryRow(
		ctx,
		GetScooterRatingSQL,
		scooterID,
		time.Now(),
	).Scan(
		&stats.TotalRatings,
		&stats.AvgClean,
		&stats.AvgControl,
		&stats.AvgSpeed,
		&stats.AvgBrakes,
		&stats.AvgOverall,
	)

	if err == pgx.ErrNoRows {
		return models.RatingStats{}, nil
	}

	return stats, err
}
