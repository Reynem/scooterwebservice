package rating

import (
	"context"
	"time"

	pb "scooterwebservice/pkg/api/proto/rating"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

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

func (r *PostgresRatingRepository) AddRating(ctx context.Context, req *pb.AddRatingRequest) error {
	dto := ProtoToDTO(req)

	query, args, err := r.builder.
		Insert("ratings").
		Columns("id", "scooter_id", "user_id", "clean", "control", "speed", "brakes", "rated_at", "valid_until").
		Values(
			dto.ID,
			dto.ScooterID,
			dto.UserID,
			dto.Clean,
			dto.Control,
			dto.Speed,
			dto.Brakes,
			dto.RatedAt,
			dto.ValidUntil,
		).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.db.Exec(ctx, query, args...)
	return err
}

func (r *PostgresRatingRepository) GetScooterRating(ctx context.Context, scooterID string) (*pb.ScooterRatingResponse, error) {
	stats, err := r.getScooterStats(ctx, scooterID)
	if err != nil {
		return nil, err
	}

	return stats.ToProto(), nil
}

func (r *PostgresRatingRepository) getScooterStats(ctx context.Context, scooterID string) (*ScooterStatsDTO, error) {
	query, args, err := r.builder.
		Select(
			"scooter_id",
			"COUNT(*) as total_ratings",
			"ROUND(AVG(clean)::numeric, 1) as avg_clean",
			"ROUND(AVG(control)::numeric, 1) as avg_control",
			"ROUND(AVG(speed)::numeric, 1) as avg_speed",
			"ROUND(AVG(brakes)::numeric, 1) as avg_brakes",
			"ROUND(AVG((clean + control + speed + brakes) / 4.0)::numeric, 1) as avg_overall",
		).
		From("ratings").
		Where(squirrel.And{
			squirrel.Eq{"scooter_id": scooterID},
			squirrel.Gt{"valid_until": time.Now()},
		}).
		GroupBy("scooter_id").
		ToSql()

	if err != nil {
		return nil, err
	}

	var stats ScooterStatsDTO
	err = r.db.QueryRow(ctx, query, args...).Scan(
		&stats.ScooterID,
		&stats.TotalRatings,
		&stats.AvgClean,
		&stats.AvgControl,
		&stats.AvgSpeed,
		&stats.AvgBrakes,
		&stats.AvgOverall,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return &ScooterStatsDTO{
				ScooterID: scooterID,
			}, nil
		}
		return nil, err
	}

	return &stats, nil
}
