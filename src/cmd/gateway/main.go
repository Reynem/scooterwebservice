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

	kafka "scooterwebservice/internal/transport/kafka/gateway"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	envPath := flag.String("env", ".env", "path to env file")
	flag.Parse()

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
		lg.Fatal(ctx, "failed to connect to GeoMap service", logger.ErrorField(err))
	}
	lg.Info(ctx, "Connected to GeoMap Service", logger.StringField("addr", geoMapAddr))

	rentalAddr := fmt.Sprintf("%s:%d", cfg.RentalServiceHost, cfg.RentalServicePort)
	rentalConn, err := grpc.NewClient(rentalAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		lg.Fatal(ctx, "failed to connect to Rental service", logger.ErrorField(err))
	}
	lg.Info(ctx, "Connected to Rental Service", logger.StringField("addr", rentalAddr))

	userAddr := fmt.Sprintf("%s:%d", cfg.UserServiceHost, cfg.UserServicePort)
	userConn, err := grpc.NewClient(userAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		lg.Fatal(ctx, "failed to connect to User service", logger.ErrorField(err))
	}
	lg.Info(ctx, "Connected to User Service", logger.StringField("addr", userAddr))

	defer userConn.Close()
	defer rentalConn.Close()
	defer geoMapConn.Close()

	geoMapGateway := clients.NewGeoMapGateway(geoMapConn)
	rentalGateway := clients.NewRentalGateway(rentalConn)
	userGateway := clients.NewUserGateway(userConn)

	geo := gateway.NewGeoMapService(geoMapGateway)
	rental := gateway.NewRentalService(rentalGateway)
	user := gateway.NewUserService(userGateway)

	ratingProducer := kafka.NewKafkaRatingProducer(
		cfg.KafkaConfig.Brokers,
		cfg.KafkaConfig.Topics.RatingEvents,
	)

	defer func() {
		if err := ratingProducer.Close(); err != nil {
			lg.Error(ctx, "failed to close kafka producer", logger.ErrorField(err))
		}
	}()
	lg.Info(ctx, "Kafka Producer started", logger.StringField("topic", cfg.KafkaConfig.Topics.RatingEvents))

	srv := server.NewGatewayServer(cfg, geo, rental, user, ratingProducer, &lg)

	wg := sync.WaitGroup{}
	wg.Add(1)

	go func() {
		defer wg.Done()
		lg.Info(ctx, fmt.Sprintf("Starting Gateway HTTP server on %s:%d", cfg.Address, cfg.Port))
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			lg.Fatal(ctx, "Server error", logger.ErrorField(err))
		}
	}()

	// --- Graceful Shutdown ---
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	lg.Info(ctx, "Graceful shutdown in progress...")
	srv.Stop(ctx)
	cancel()
	wg.Wait()
	lg.Info(ctx, "All services stopped gracefully")
}
