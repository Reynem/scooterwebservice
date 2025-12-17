package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	repos "scooterwebservice/internal/repositories/rental"
	"scooterwebservice/internal/services/rental"
	"scooterwebservice/internal/services/rental/config"
	grpc "scooterwebservice/internal/transport/grpc/rental"
	kafkaProducer "scooterwebservice/internal/transport/kafka/rental"
	"scooterwebservice/pkg/database"
	"scooterwebservice/pkg/logger"
	"strconv"
	"sync"
	"syscall"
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

	db, err := database.NewPostgres(cfg.PostgresConfig)
	if err != nil {
		lg.Fatal(ctx, "failed to connect to database", logger.StringField("err", err.Error()))
		return
	}

	producer := kafkaProducer.NewKafkaProducer(
		cfg.KafkaConfig.Brokers,
		cfg.KafkaConfig.Topics.TripEvents,
	)

	defer func() {
		if err := producer.Close(); err != nil {
			lg.Error(ctx, "Error closing Kafka producer", logger.StringField("err", err.Error()))
		}
	}()

	repo := repos.NewPostgresRepository(db.Pool)

	svc := rental.NewRentalService(repo, producer, cfg.ReservationTTL, cfg.PricePerMinute, cfg.PriceBaseUnlock)

	server := grpc.NewRentalServer(
		svc,
		&lg,
		cfg.Address,
		cfg.Port,
	)

	wg := sync.WaitGroup{}
	wg.Add(2)

	go func() {
		defer wg.Done()
		lg.Info(ctx, "Starting gRPC server on "+cfg.Address+":"+strconv.Itoa(cfg.Port))
		if err := server.Run(); err != nil {
			lg.Fatal(ctx, "gRPC server error", logger.StringField("err", err.Error()))
			return
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	lg.Info(ctx, "Graceful shutdown in progress...")

	lg.Info(ctx, "Stopping server")
	server.Stop()

	lg.Info(ctx, "Stopping Kafka consumer by cancelling context")
	cancel()

	lg.Info(ctx, "Closing database")
	db.Close()
	lg.Info(ctx, "Database closed")

	wg.Wait()
	lg.Info(ctx, "All services stopped gracefully")
	fmt.Println("Server Stopped")
}
