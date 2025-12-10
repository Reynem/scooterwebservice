package rating

import (
	"context"
	"fmt"
	"math"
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
			ROUND(AVG((clean + control + speed + brakes) / 4.0)::numeric, 1) as avg_overall,
			MAX(created_at) as last_rating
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

func (r *PostgresRatingRepository) ProcessEvent(ctx context.Context, event models.KafkaEvent) error {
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

func (r *PostgresRatingRepository) GetScooterRating(ctx context.Context, scooterID string) (models.ScooterRating, error) {
	stats, err := r.scanRatingStats(ctx, scooterID)

	if err != nil {
		if err == pgx.ErrNoRows {
			return r.buildRating(scooterID, ratingStats{}), nil
		}

		return models.ScooterRating{}, fmt.Errorf("failed to get scooter rating: %w", err)
	}

	return r.buildRating(scooterID, stats), nil
}

// --- private ---
type ratingStats struct {
	totalRatings int
	avgClean     float64
	avgControl   float64
	avgSpeed     float64
	avgBrakes    float64
	avgOverall   float64
}

func (r *PostgresRatingRepository) scanRatingStats(ctx context.Context, scooterID string) (ratingStats, error) {
	var stats ratingStats

	err := r.db.QueryRow(ctx, GetScooterRatingSQL, scooterID, time.Now()).Scan(
		&stats.totalRatings,
		&stats.avgClean,
		&stats.avgControl,
		&stats.avgSpeed,
		&stats.avgBrakes,
		&stats.avgOverall,
	)

	return stats, err
}

func (r *PostgresRatingRepository) buildRating(scooterID string, stats ratingStats) models.ScooterRating {
	return models.ScooterRating{
		ScooterID:    scooterID,
		TotalRatings: stats.totalRatings,
		Overall: models.OverallRating{
			Stars: roundToStars(stats.avgOverall),
			Score: stats.avgOverall,
		},
		Categories: []models.Category{
			{Name: "Чистота", Key: "clean", Stars: roundToStars(stats.avgClean), Score: stats.avgClean},
			{Name: "Управляемость", Key: "control", Stars: roundToStars(stats.avgControl), Score: stats.avgControl},
			{Name: "Скорость", Key: "speed", Stars: roundToStars(stats.avgSpeed), Score: stats.avgSpeed},
			{Name: "Тормоза", Key: "brakes", Stars: roundToStars(stats.avgBrakes), Score: stats.avgBrakes},
		},
	}
}

func roundToStars(score float64) int {
	if score <= 0 {
		return 0
	}

	stars := int(math.Round(score))
	if stars < 1 {
		return 1
	}

	if stars > 5 {
		return 5
	}
	return stars
}
