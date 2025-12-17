package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"scooterwebservice/internal/services/gateway"
	"scooterwebservice/internal/services/gateway/config"
	"scooterwebservice/internal/services/gateway/models"
	kafka "scooterwebservice/internal/transport/kafka/gateway"
	"scooterwebservice/pkg/failover"
	"scooterwebservice/pkg/logger"
	"strconv"
	"strings"
	"time"
)

const (
	FailoverMaxRetries    = 3
	FailoverBaseDelay     = 100 * time.Millisecond
	FailoverGlobalTimeout = 3 * time.Second
)

func (s *GatewayServer) executeWithFailover(ctx context.Context, opName string, operation func() (interface{}, error)) (interface{}, error) {
	var result interface{}

	lg := logger.LoggerFromContext(ctx)

	err := failover.Timeout(func() error {
		return failover.Retry(func() error {
			var opErr error
			result, opErr = operation()

			if opErr != nil {
				lg.Info(ctx, "Operation attempt failed, retrying",
					logger.StringField("op", opName),
					logger.ErrorField(opErr))
			}
			return opErr
		}, FailoverMaxRetries, FailoverBaseDelay)
	}, FailoverGlobalTimeout)

	if err != nil {
		lg.Error(ctx, "Operation failed after all retries or timeout",
			logger.StringField("op", opName),
			logger.ErrorField(err))
	}

	return result, err
}

type ctxKey string

const UserIDKey ctxKey = "user_id"

type GatewayServer struct {
	cfg      *config.GatewayConfig
	geomap   *gateway.GeoMapService
	rental   *gateway.RentalService
	producer *kafka.KafkaRatingProducer
	user     *gateway.UserService
	lg       *logger.Logger
	mux      *http.ServeMux
	server   *http.Server
}

func (s *GatewayServer) withCors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func NewGatewayServer(cfg *config.GatewayConfig, geo *gateway.GeoMapService, rental *gateway.RentalService, user *gateway.UserService, producer *kafka.KafkaRatingProducer, lg *logger.Logger) *GatewayServer {
	s := &GatewayServer{
		cfg:      cfg,
		geomap:   geo,
		rental:   rental,
		producer: producer,
		user:     user,
		lg:       lg,
		mux:      http.NewServeMux(),
	}

	s.registerRoutes()

	handler := s.withLogging(s.withCors(s.mux))

	s.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: handler,
	}

	return s
}

func (s *GatewayServer) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "authorization header is required", http.StatusUnauthorized)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "invalid authorization format", http.StatusUnauthorized)
			return
		}
		token := parts[1]

		userID, valid, err := s.user.ValidateToken(r.Context(), token)
		if err != nil || !valid {
			http.Error(w, "invalid or expired token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), UserIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *GatewayServer) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get("X-Request-ID")
		if reqID == "" {
			reqID = fmt.Sprintf("%d", time.Now().UnixNano())
		}

		ctx := logger.WithRequestID(r.Context(), reqID)
		ctx = context.WithValue(ctx, logger.LoggerKey, s.lg)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *GatewayServer) registerRoutes() {
	s.mux.HandleFunc(s.cfg.UserRegisterPath, s.handleRegister)
	s.mux.HandleFunc(s.cfg.UserLoginPath, s.handleLogin)
	s.mux.HandleFunc(s.cfg.GeoMapServicePath, s.handleGetScootersInRadius)

	s.mux.Handle(s.cfg.UserProfilePath, s.authMiddleware(http.HandlerFunc(s.handleGetProfile)))
	s.mux.Handle(s.cfg.RentalReservePath, s.authMiddleware(http.HandlerFunc(s.handleReserve)))
	s.mux.Handle(s.cfg.RentalStartPath, s.authMiddleware(http.HandlerFunc(s.handleStartTrip)))
	s.mux.Handle(s.cfg.RentalEndPath, s.authMiddleware(http.HandlerFunc(s.handleEndTrip)))
	s.mux.Handle(s.cfg.RentalActivePath, s.authMiddleware(http.HandlerFunc(s.handleGetActiveTrip)))
	s.mux.Handle(s.cfg.RentalHistoryPath, s.authMiddleware(http.HandlerFunc(s.handleGetHistory)))
	s.mux.Handle(s.cfg.RatingPath, s.authMiddleware(http.HandlerFunc(s.handleRateTrip)))
}
func (s *GatewayServer) Start() error {
	return s.server.ListenAndServe()
}

func (s *GatewayServer) Stop(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

func (s *GatewayServer) handleGetScootersInRadius(w http.ResponseWriter, r *http.Request) {
	var lat, lon, rad float64
	var err error

	switch r.Method {
	case http.MethodGet:
		query := r.URL.Query()
		latStr := query.Get("latitude")
		lonStr := query.Get("longitude")
		radStr := query.Get("radius")

		lat, err = strconv.ParseFloat(latStr, 64)
		if err != nil {
			http.Error(w, "invalid latitude", http.StatusBadRequest)
			return
		}

		lon, err = strconv.ParseFloat(lonStr, 64)
		if err != nil {
			http.Error(w, "invalid longitude", http.StatusBadRequest)
			return
		}

		rad, err = strconv.ParseFloat(radStr, 64)
		if err != nil {
			http.Error(w, "invalid radius", http.StatusBadRequest)
			return
		}

	case http.MethodPost:
		var req models.RadiusRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}
		lat = req.Latitude
		lon = req.Longitude
		rad = req.Radius

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	res, err := s.executeWithFailover(r.Context(), "GeoMap.GetScooters", func() (interface{}, error) {
		return s.geomap.GetScootersInRadius(r.Context(), lat, lon, rad)
	})

	response := models.GeoMapResponse{Scooters: res.([]models.Scooter)}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *GatewayServer) handleReserve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := r.Context().Value(UserIDKey).(string)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req models.ReserveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	res, err := s.executeWithFailover(r.Context(), "Rental.Reserve", func() (interface{}, error) {
		return s.rental.Reserve(r.Context(), userID, req.ScooterID)
	})

	if err != nil {
		http.Error(w, "rental service failed to reserve scooter", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (s *GatewayServer) handleGetActiveTrip(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := r.Context().Value(UserIDKey).(string)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	trip, err := s.rental.GetActive(r.Context(), userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("get active trip failed: %v", err), http.StatusInternalServerError)
		return
	}

	if trip == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trip)
}

func (s *GatewayServer) handleStartTrip(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := r.Context().Value(UserIDKey).(string)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req models.StartTripRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	res, err := s.executeWithFailover(r.Context(), "Rental.Start", func() (interface{}, error) {
		return s.rental.Start(r.Context(), req.TripID, userID, req.Latitude, req.Longitude)
	})

	if err != nil {
		http.Error(w, "failed to start trip", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (s *GatewayServer) handleEndTrip(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := r.Context().Value(UserIDKey).(string)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req models.EndTripRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	res, err := s.executeWithFailover(r.Context(), "Rental.End", func() (interface{}, error) {
		return s.rental.End(r.Context(), req.TripID, userID, req.Latitude, req.Longitude)
	})

	if err != nil {
		http.Error(w, "failed to end trip", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (s *GatewayServer) handleGetHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := r.Context().Value(UserIDKey).(string)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	query := r.URL.Query()
	pageStr := query.Get("page")
	limitStr := query.Get("limit")

	page, err := strconv.ParseInt(pageStr, 10, 32)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.ParseInt(limitStr, 10, 32)
	if err != nil || limit < 1 || limit > 50 {
		limit = 10
	}

	trips, total, err := s.rental.GetHistory(
		r.Context(),
		userID,
		int32(page),
		int32(limit),
	)

	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get trip history: %v", err), http.StatusInternalServerError)
		return
	}

	response := models.TripHistoryResponse{
		Trips: trips,
		Total: total,
		Page:  int32(page),
		Limit: int32(limit),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *GatewayServer) handleRegister(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	lg := logger.LoggerFromContext(ctx)

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Nickname string `json:"nickname"`
		Login    string `json:"login"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		lg.Error(ctx, "Failed to decode register body", logger.ErrorField(err))
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	lg.Info(ctx, "Registering user", logger.StringField("login", req.Login))

	resp, err := s.user.Register(ctx, req.Nickname, req.Login, req.Password)
	if err != nil {
		lg.Error(ctx, "User service Register call failed", logger.ErrorField(err))
		http.Error(w, fmt.Sprintf("registration failed: %v", err), http.StatusInternalServerError)
		return
	}

	lg.Info(ctx, "User registered successfully", logger.StringField("user_id", resp.ID))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s *GatewayServer) handleLogin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	lg := logger.LoggerFromContext(ctx)

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		lg.Error(ctx, "Failed to decode login body", logger.ErrorField(err))
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	lg.Info(ctx, "Login attempt", logger.StringField("login", req.Login))

	resp, err := s.user.Login(ctx, req.Login, req.Password)
	if err != nil {
		lg.Info(ctx, "Invalid login attempt", logger.StringField("login", req.Login))
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	lg.Info(ctx, "User logged in successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s *GatewayServer) handleGetProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	lg := logger.LoggerFromContext(ctx)

	authHeader := r.Header.Get("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")
	token = strings.TrimSpace(token)

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := ctx.Value(UserIDKey).(string)
	if !ok {
		lg.Error(ctx, "UserID missing in context after authMiddleware")
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	lg.Debug(ctx, "Fetching profile", logger.StringField("user_id", userID))

	res, err := s.executeWithFailover(ctx, "User.GetProfile", func() (interface{}, error) {
		return s.user.GetProfile(ctx, token)
	})

	if err != nil {
		http.Error(w, "user service unavailable", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (s *GatewayServer) handleRateTrip(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := r.Context()
	lg := logger.LoggerFromContext(ctx)

	userID, ok := ctx.Value(UserIDKey).(string)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req models.RateEvent
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		lg.Error(ctx, "Failed to decode rating body", logger.ErrorField(err))
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	req.UserID = userID
	if req.Timestamp.IsZero() {
		req.Timestamp = time.Now().UTC()
	}

	if req.ScooterID == "" || req.TripID == "" {
		http.Error(w, "scooter_id and trip_id are required", http.StatusBadRequest)
		return
	}

	lg.Info(ctx, "Processing trip rating",
		logger.StringField("trip_id", req.TripID),
		logger.StringField("user_id", userID))

	_, err := s.executeWithFailover(ctx, "Kafka.SendRating", func() (interface{}, error) {
		return nil, s.producer.SendRating(ctx, req)
	})

	if err != nil {
		http.Error(w, "failed to submit rating", http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}
