package rating

import (
	"time"

	pb "scooterwebservice/pkg/api/proto/rating"

	"github.com/google/uuid"
)

type RatingDTO struct {
	ID         string    `db:"id"`
	ScooterID  string    `db:"scooter_id"`
	UserID     string    `db:"user_id"`
	Clean      int       `db:"clean"`
	Control    int       `db:"control"`
	Speed      int       `db:"speed"`
	Brakes     int       `db:"brakes"`
	RatedAt    time.Time `db:"rated_at"`
	ValidUntil time.Time `db:"valid_until"`
}

func (r *RatingDTO) Average() float64 {
	return float64(r.Clean+r.Control+r.Speed+r.Brakes) / 4
}

func (r *RatingDTO) IsValid() bool {
	return time.Now().Before(r.ValidUntil)
}

func ProtoToDTO(req *pb.AddRatingRequest) *RatingDTO {
	now := time.Now()
	return &RatingDTO{
		ID:         uuid.New().String(),
		ScooterID:  req.ScooterId,
		UserID:     req.UserId,
		Clean:      int(req.Clean),
		Control:    int(req.Control),
		Speed:      int(req.Speed),
		Brakes:     int(req.Brakes),
		RatedAt:    now,
		ValidUntil: now.Add(24 * time.Hour),
	}
}

type ScooterStatsDTO struct {
	ScooterID    string  `db:"scooter_id"`
	TotalRatings int     `db:"total_ratings"`
	AvgClean     float64 `db:"avg_clean"`
	AvgControl   float64 `db:"avg_control"`
	AvgSpeed     float64 `db:"avg_speed"`
	AvgBrakes    float64 `db:"avg_brakes"`
	AvgOverall   float64 `db:"avg_overall"`
}

func (s *ScooterStatsDTO) ToProto() *pb.ScooterRatingResponse {
	if s == nil {
		return &pb.ScooterRatingResponse{
			ScooterId:    "",
			TotalRatings: 0,
			Overall:      &pb.OverallRating{Stars: 0, Score: 0},
			Categories:   []*pb.CategoryRating{},
		}
	}

	stars := int32(s.AvgOverall)

	return &pb.ScooterRatingResponse{
		ScooterId:    s.ScooterID,
		TotalRatings: int32(s.TotalRatings),
		Overall: &pb.OverallRating{
			Stars: stars,
			Score: s.AvgOverall,
		},
		Categories: []*pb.CategoryRating{
			{
				Name:  "Чистота",
				Key:   "clean",
				Stars: int32(s.AvgClean),
				Score: s.AvgClean,
			},
			{
				Name:  "Управляемость",
				Key:   "control",
				Stars: int32(s.AvgControl),
				Score: s.AvgControl,
			},
			{
				Name:  "Скорость",
				Key:   "speed",
				Stars: int32(s.AvgSpeed),
				Score: s.AvgSpeed,
			},
			{
				Name:  "Тормоза",
				Key:   "brakes",
				Stars: int32(s.AvgBrakes),
				Score: s.AvgBrakes,
			},
		},
	}
}
