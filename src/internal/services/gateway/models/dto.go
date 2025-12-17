package models

type RadiusRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Radius    float64 `json:"radius"`
}

type RatingCategory struct {
	Name  string  `json:"name"`
	Key   string  `json:"key"`
	Stars int32   `json:"stars"`
	Score float64 `json:"score"`
}

type ScooterRating struct {
	Overall      float64          `json:"overall"`
	TotalRatings int32            `json:"total_ratings"`
	Categories   []RatingCategory `json:"categories"`
}

type Scooter struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Charge    int32         `json:"current_charge"`
	Latitude  float64       `json:"latitude"`
	Longitude float64       `json:"longitude"`
	Status    string        `json:"status"`
	UpdatedAt int64         `json:"updated_at"`
	Rating    ScooterRating `json:"rating"`
}

type GeoMapResponse struct {
	Scooters []Scooter `json:"scooters"`
}
