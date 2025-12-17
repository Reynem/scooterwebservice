package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"scooterwebservice/internal/services/gateway"
	"scooterwebservice/internal/services/gateway/config"
	"scooterwebservice/internal/services/gateway/models"
	"strconv"
)

type GatewayServer struct {
	srv     *http.Server
	mux     *http.ServeMux
	service *gateway.GeoMapService
	cfg     *config.GatewayConfig
}

func NewGatewayServer(cfg *config.GatewayConfig, service *gateway.GeoMapService) *GatewayServer {
	mux := http.NewServeMux()
	server := &GatewayServer{
		mux:     mux,
		service: service,
		cfg:     cfg,
	}

	server.registerRoutes()

	server.srv = &http.Server{
		Addr:    cfg.Address + ":" + strconv.Itoa(cfg.Port),
		Handler: mux,
	}

	return server
}

func (s *GatewayServer) registerRoutes() {
	s.mux.HandleFunc(s.cfg.GeoMapServicePath, s.handleGetScootersInRadius)
}

func (s *GatewayServer) Start() error {
	return s.srv.ListenAndServe()
}

func (s *GatewayServer) Stop(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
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

	scooters, err := s.service.GetScootersInRadius(r.Context(), lat, lon, rad)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get scooters: %v", err), http.StatusInternalServerError)
		return
	}

	response := models.GeoMapResponse{Scooters: scooters}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
