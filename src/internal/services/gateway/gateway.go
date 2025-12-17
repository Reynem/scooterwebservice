package gateway

import (
	"context"
	"scooterwebservice/internal/services/gateway/models"
	"scooterwebservice/pkg/logger"
)

type GeoMapService struct {
	geoMap models.GeoMapGateway
}

func NewGeoMapService(geoMap models.GeoMapGateway) *GeoMapService {
	return &GeoMapService{geoMap: geoMap}
}

func (s *GeoMapService) GetScootersInRadius(ctx context.Context, lat float64, lon float64, rad float64) ([]models.Scooter, error) {
	lg := logger.LoggerFromContext(ctx)

	lg.Info(ctx, "Searching for scooters in radius",
		logger.Float64Field("latitude", lat),
		logger.Float64Field("longitude", lon),
		logger.Float64Field("radius_meters", rad),
	)

	scooters, err := s.geoMap.GetScootersInRadius(ctx, lat, lon, rad)
	if err != nil {
		lg.Error(ctx, "Failed to fetch scooters from GeoMap service",
			logger.ErrorField(err),
			logger.Float64Field("lat", lat),
			logger.Float64Field("lon", lon),
		)
		return nil, err
	}

	lg.Info(ctx, "Scooters search completed",
		logger.Int32Field("found_count", int32(len(scooters))),
		logger.Float64Field("radius", rad),
	)

	return scooters, nil
}

type RentalService struct {
	rental models.RentalGateway
}

func NewRentalService(rental models.RentalGateway) *RentalService {
	return &RentalService{rental: rental}
}

func (s *RentalService) Reserve(ctx context.Context, userID, scooterID string) (*models.ReserveResponse, error) {
	lg := logger.LoggerFromContext(ctx)
	lg.Info(ctx, "Attempting to reserve scooter",
		logger.StringField("user_id", userID),
		logger.StringField("scooter_id", scooterID))

	resp, err := s.rental.Reserve(ctx, userID, scooterID)
	if err != nil {
		lg.Error(ctx, "Failed to reserve scooter", logger.StringField("err", err.Error()))
		return nil, err
	}

	lg.Info(ctx, "Scooter reserved successfully", logger.StringField("trip_id", resp.TripID))
	return resp, nil
}

func (s *RentalService) CancelReserve(ctx context.Context, tripID, userID string) error {
	lg := logger.LoggerFromContext(ctx)
	lg.Info(ctx, "Canceling reservation",
		logger.StringField("trip_id", tripID),
		logger.StringField("user_id", userID))

	if err := s.rental.CancelReserve(ctx, tripID, userID); err != nil {
		lg.Error(ctx, "Failed to cancel reservation", logger.StringField("err", err.Error()))
		return err
	}
	return nil
}

func (s *RentalService) Start(ctx context.Context, tripID, userID string, lat, lon float64) (*models.Trip, error) {
	lg := logger.LoggerFromContext(ctx)
	lg.Info(ctx, "Starting trip",
		logger.StringField("trip_id", tripID),
		logger.Float64Field("lat", lat),
		logger.Float64Field("lon", lon))

	trip, err := s.rental.Start(ctx, tripID, userID, lat, lon)
	if err != nil {
		lg.Error(ctx, "Failed to start trip", logger.StringField("err", err.Error()))
		return nil, err
	}
	return trip, nil
}

func (s *RentalService) End(ctx context.Context, tripID, userID string, lat, lon float64) (*models.Trip, error) {
	lg := logger.LoggerFromContext(ctx)
	lg.Info(ctx, "Ending trip",
		logger.StringField("trip_id", tripID),
		logger.Float64Field("lat", lat),
		logger.Float64Field("lon", lon))

	trip, err := s.rental.End(ctx, tripID, userID, lat, lon)
	if err != nil {
		lg.Error(ctx, "Failed to end trip", logger.StringField("err", err.Error()))
		return nil, err
	}

	lg.Info(ctx, "Trip finished",
		logger.StringField("trip_id", tripID),
		logger.Float64Field("cost", trip.TotalCost),
		logger.Float64Field("distance", trip.TotalDistance))
	return trip, nil
}

func (s *RentalService) GetActive(ctx context.Context, userID string) (*models.Trip, error) {
	lg := logger.LoggerFromContext(ctx)
	lg.Debug(ctx, "Fetching active trip", logger.StringField("user_id", userID))

	return s.rental.GetActive(ctx, userID)
}

func (s *RentalService) GetHistory(ctx context.Context, userID string, page, limit int32) ([]*models.Trip, int32, error) {
	lg := logger.LoggerFromContext(ctx)
	lg.Info(ctx, "Fetching trip history",
		logger.StringField("user_id", userID),
		logger.Int32Field("page", page),
		logger.Int32Field("limit", limit))

	trips, total, err := s.rental.GetHistory(ctx, userID, page, limit)
	if err != nil {
		lg.Error(ctx, "Failed to fetch history", logger.StringField("err", err.Error()))
		return nil, 0, err
	}

	lg.Info(ctx, "History fetched",
		logger.Int32Field("count", int32(len(trips))),
		logger.Int32Field("total_in_db", total))
	return trips, total, nil
}

type UserService struct {
	userGateway models.UserGateway
}

func NewUserService(ug models.UserGateway) *UserService {
	return &UserService{userGateway: ug}
}

func (s *UserService) Register(ctx context.Context, nickname, login, password string) (*models.AuthResponse, error) {
	lg := logger.LoggerFromContext(ctx)
	lg.Info(ctx, "Registering new user", logger.StringField("nickname", nickname), logger.StringField("login", login))

	resp, err := s.userGateway.Register(ctx, nickname, login, password)
	if err != nil {
		lg.Error(ctx, "Registration failed", logger.ErrorField(err))
		return nil, err
	}
	return resp, nil
}

func (s *UserService) Login(ctx context.Context, login, password string) (*models.AuthResponse, error) {
	lg := logger.LoggerFromContext(ctx)
	lg.Info(ctx, "User login attempt", logger.StringField("login", login))

	resp, err := s.userGateway.Login(ctx, login, password)
	if err != nil {
		lg.Error(ctx, "Login failed", logger.ErrorField(err))
		return nil, err
	}
	return resp, nil
}

func (s *UserService) GetProfile(ctx context.Context, userID string) (*models.User, error) {
	lg := logger.LoggerFromContext(ctx)
	lg.Debug(ctx, "Fetching user profile", logger.StringField("user_id", userID))

	user, err := s.userGateway.GetUser(ctx, userID)
	if err != nil {
		lg.Error(ctx, "Failed to get user profile", logger.ErrorField(err), logger.StringField("user_id", userID))
		return nil, err
	}
	return user, nil
}

func (s *UserService) TopUpBalance(ctx context.Context, userID string, amount float64) (float64, error) {
	lg := logger.LoggerFromContext(ctx)
	lg.Info(ctx, "Updating user balance",
		logger.StringField("user_id", userID),
		logger.Float64Field("amount", amount),
	)

	newBalance, err := s.userGateway.UpdateBalance(ctx, userID, amount, "top_up")
	if err != nil {
		lg.Error(ctx, "Balance update failed", logger.ErrorField(err))
		return 0, err
	}
	return newBalance, nil
}

func (s *UserService) ValidateToken(ctx context.Context, token string) (string, bool, error) {
	lg := logger.LoggerFromContext(ctx)

	lg.Debug(ctx, "Validating token via User service")

	userID, valid, err := s.userGateway.ValidateToken(ctx, token)
	if err != nil {
		lg.Error(ctx, "gRPC call to ValidateToken failed", logger.ErrorField(err))
		return "", false, err
	}

	if !valid {
		lg.Info(ctx, "Token is invalid or expired")
		return "", false, nil
	}

	return userID, true, nil
}
