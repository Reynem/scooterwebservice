package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"scooterwebservice/internal/services/gateway"
	"scooterwebservice/internal/services/gateway/config"
	"scooterwebservice/pkg/logger"
	"sync"
	"syscall"

	clients "scooterwebservice/internal/transport/grpc/gateway/client"
	server "scooterwebservice/internal/transport/http/gateway"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	envPath := flag.String("env", ".env", "path to env file")
	flag.Parse()

	log.Printf("env path: %s", *envPath)

	cfg, err := config.ParseConfig(*envPath)
	if err != nil {
		log.Fatalf("Config error: %v", err)
	}

	lg := logger.NewLogger(cfg.LogLevel)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ctx = logger.WithRequestID(ctx, "system")

	geoMapAddr := fmt.Sprintf("%s:%d", cfg.GeoMapServiceHost, cfg.GeoMapServicePort)
	geoMapConn, err := grpc.NewClient(geoMapAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		lg.Fatal(ctx, "failed to connect to GeoMap service", logger.StringField("err", err.Error()))
	}

	rentalAddr := fmt.Sprintf("%s:%d", cfg.RentalServiceHost, cfg.RentalServicePort)
	rentalConn, err := grpc.NewClient(rentalAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		lg.Fatal(ctx, "failed to connect to Rental service", logger.StringField("err", err.Error()))
	}

	defer rentalConn.Close()
	defer geoMapConn.Close()

	geoMapGateway := clients.NewGeoMapGateway(geoMapConn)
	rentalGateway := clients.NewRentalGateway(rentalConn)

	geo := gateway.NewGeoMapService(geoMapGateway)
	rental := gateway.NewRentalService(rentalGateway)

	srv := server.NewGatewayServer(cfg, geo, rental, &lg)

	wg := sync.WaitGroup{}
	wg.Add(1)

	go func() {
		defer wg.Done()
		lg.Info(ctx, fmt.Sprintf("Starting Gateway HTTP server on %s:%d", cfg.Address, cfg.Port))
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			lg.Fatal(ctx, "Server error", logger.StringField("err", err.Error()))
		}
	}()

	// --- Graceful Shutdown ---
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	lg.Info(ctx, "Graceful shutdown in progress...")

	lg.Info(ctx, "Stopping server")
	srv.Stop(ctx)

	lg.Info(ctx, "Stopping Kafka consumers by cancelling context")
	cancel()

	lg.Info(ctx, "Waiting for services to finish...")
	wg.Wait()
	lg.Info(ctx, "All services stopped gracefully")
	lg.Info(ctx, "Server Stopped")
}
