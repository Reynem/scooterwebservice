package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"scooterwebservice/internal/services/geomap"
	"scooterwebservice/internal/services/geomap/config"
	"scooterwebservice/internal/transport/grpc/geomap/client"
	"scooterwebservice/internal/transport/grpc/geomap/server"
	kafkaConsumer "scooterwebservice/internal/transport/kafka"
	kafkaAdapter "scooterwebservice/internal/transport/kafka/geomap"
	"scooterwebservice/pkg/cache"
	"scooterwebservice/pkg/logger"
	"strconv"
	"sync"
	"syscall"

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
	ctx = context.WithValue(ctx, logger.LoggerKey, lg)

	redisCache, err := cache.NewRedis(cfg.RedisConfig)
	if err != nil {
		lg.Fatal(ctx, "failed to connect to redis", logger.StringField("err", err.Error()))
		return
	}

	scooterAddr := fmt.Sprintf("%s:%d", cfg.ScooterServiceHost, cfg.ScooterServicePort)
	scooterConn, err := grpc.NewClient(scooterAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		lg.Fatal(ctx, "failed to connect to ScooterService", logger.StringField("err", err.Error()))
	}
	defer scooterConn.Close()

	ratingAddr := fmt.Sprintf("%s:%d", cfg.RatingServiceHost, cfg.RatingServicePort)
	ratingConn, err := grpc.NewClient(ratingAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		lg.Fatal(ctx, "failed to connect to RatingService", logger.StringField("err", err.Error()))
	}
	defer ratingConn.Close()

	scooterClient := client.NewGRPCScooterClient(scooterConn)
	ratingClient := client.NewGRPCRatingClient(ratingConn)

	geoMapService, err := geomap.NewGeoMapService(ctx, scooterClient, ratingClient, redisCache, cfg.RedisConfig.TTL, false)
	if err != nil {
		lg.Fatal(ctx, "failed to initialize GeoMapService (initCache)", logger.StringField("err", err.Error()))
	}

	wg := sync.WaitGroup{}

	tripConsumer := kafkaConsumer.NewConsumer(
		cfg.KafkaConfig.Brokers,
		cfg.KafkaConfig.GroupID,
		cfg.KafkaConfig.Topics.TripEvents,
		kafkaAdapter.NewTripEventHandler(geoMapService),
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		lg.Info(ctx, "Starting Kafka consumer on topic trip-events")
		if err := tripConsumer.Run(ctx); err != nil {
			lg.Error(ctx, "Trip consumer stopped with error", logger.StringField("err", err.Error()))
		}
	}()

	ratingConsumer := kafkaConsumer.NewConsumer(
		cfg.KafkaConfig.Brokers,
		cfg.KafkaConfig.GroupID,
		cfg.KafkaConfig.Topics.RatingEvents,
		kafkaAdapter.NewRatingEventHandler(geoMapService),
	)

	wg.Add(1)
	go func() {
		defer wg.Done()
		lg.Info(ctx, "Starting Kafka consumer on topic rating-events")
		if err := ratingConsumer.Run(ctx); err != nil {
			lg.Error(ctx, "Rating consumer stopped with error", logger.StringField("err", err.Error()))
		}
	}()

	srv := server.NewGeoMapServer(geoMapService, cfg.Address, cfg.Port, &lg)
	wg.Add(1)

	go func() {
		defer wg.Done()
		lg.Info(ctx, "Starting gRPC server on "+cfg.Address+":"+strconv.Itoa(cfg.Port))
		if err := srv.Run(); err != nil {
			lg.Fatal(ctx, "gRPC server error", logger.StringField("err", err.Error()))
			return
		}
	}()

	// --- Graceful Shutdown ---
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	lg.Info(ctx, "Graceful shutdown in progress...")

	lg.Info(ctx, "Stopping server")
	srv.Stop()

	lg.Info(ctx, "Stopping Kafka consumers by cancelling context")
	cancel()

	lg.Info(ctx, "Waiting for services to finish...")
	wg.Wait()
	lg.Info(ctx, "All services stopped gracefully")
	lg.Info(ctx, "Server Stopped")
}
