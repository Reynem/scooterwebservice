package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"scooterwebservice/internal/services/gateway"
	"scooterwebservice/internal/services/gateway/config"
	"scooterwebservice/internal/services/gateway/models"
	"scooterwebservice/pkg/logger"
	"strconv"
	"time"
)

type GatewayServer struct {
	cfg    *config.GatewayConfig
	geomap *gateway.GeoMapService
	rental *gateway.RentalService
	lg     *logger.Logger
	mux    *http.ServeMux
	server *http.Server
}

func NewGatewayServer(cfg *config.GatewayConfig, geo *gateway.GeoMapService, rental *gateway.RentalService, lg *logger.Logger,
) *GatewayServer {
	s := &GatewayServer{
		cfg:    cfg,
		geomap: geo,
		rental: rental,
		lg:     lg,
		mux:    http.NewServeMux(),
	}

	s.registerRoutes()

	handler := s.withLogging(s.mux)

	s.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: handler,
	}

	return s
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
	s.mux.HandleFunc(s.cfg.GeoMapServicePath, s.handleGetScootersInRadius)

	s.mux.HandleFunc(s.cfg.RentalReservePath, s.handleReserve)
	s.mux.HandleFunc(s.cfg.RentalStartPath, s.handleStartTrip)
	s.mux.HandleFunc(s.cfg.RentalEndPath, s.handleEndTrip)
	s.mux.HandleFunc(s.cfg.RentalActivePath, s.handleGetActiveTrip)
	s.mux.HandleFunc(s.cfg.RentalHistoryPath, s.handleGetHistory)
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

	scooters, err := s.geomap.GetScootersInRadius(r.Context(), lat, lon, rad)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get scooters: %v", err), http.StatusInternalServerError)
		return
	}

	response := models.GeoMapResponse{Scooters: scooters}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *GatewayServer) handleReserve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.ReserveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	response, err := s.rental.Reserve(r.Context(), req.UserID, req.ScooterID)
	if err != nil {
		http.Error(w, fmt.Sprintf("reserve failed: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *GatewayServer) handleGetActiveTrip(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id is required", http.StatusBadRequest)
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

	var req models.StartTripRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	trip, err := s.rental.Start(r.Context(), req.TripID, req.UserID, req.Latitude, req.Longitude)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to start trip: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trip)
}

func (s *GatewayServer) handleEndTrip(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.EndTripRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	trip, err := s.rental.End(r.Context(), req.TripID, req.UserID, req.Latitude, req.Longitude)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to end trip: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trip)
}

func (s *GatewayServer) handleGetHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query()
	userID := query.Get("user_id")
	pageStr := query.Get("page")
	limitStr := query.Get("limit")

	if userID == "" {
		http.Error(w, "user_id is required", http.StatusBadRequest)
		return
	}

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
