package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	repos "scooterwebservice/internal/repositories/scooter"
	"scooterwebservice/internal/services/scooter"
	"scooterwebservice/internal/services/scooter/config"
	srv "scooterwebservice/internal/transport/grpc/scooter"
	"scooterwebservice/internal/transport/kafka"
	"scooterwebservice/internal/transport/kafka/events"
	cons "scooterwebservice/internal/transport/kafka/scooter"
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

	repo := repos.NewScooterRepository(db.Pool)

	svc := scooter.NewScooterService(repo)

	srv := srv.NewServer(svc, cfg.Address, cfg.Port)

	wg := sync.WaitGroup{}
	wg.Add(2)

	go func() {
		defer wg.Done()
		lg.Info(ctx, "Starting gRPC server on "+cfg.Address+":"+strconv.Itoa(cfg.Port))
		if err := srv.Run(); err != nil {
			lg.Fatal(ctx, "gRPC server error", logger.StringField("err", err.Error()))
			return
		}
	}()

	tripConsumerHandler := cons.NewTripEventConsumer(svc)

	consumer := kafka.NewConsumer[events.TripEvent](
		cfg.KafkaConfig.Brokers,
		cfg.KafkaConfig.GroupID,
		cfg.KafkaConfig.Topics.TripEvents,
		tripConsumerHandler,
	)

	go func() {
		defer wg.Done()
		lg.Info(ctx, "Starting Kafka consumer on topic "+cfg.KafkaConfig.Topics.TripEvents)

		if err := consumer.Run(ctx); err != nil {
			lg.Error(ctx, "Kafka consumer failed unexpectedly", logger.StringField("err", err.Error()))
		}
	}()

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	lg.Info(ctx, "Graceful shutdown in progress...")

	lg.Info(ctx, "Stopping server")
	srv.Stop()

	lg.Info(ctx, "Stopping Kafka consumer by cancelling context")
	cancel()

	lg.Info(ctx, "Closing database")
	db.Close()
	lg.Info(ctx, "Database closed")

	wg.Wait()
	lg.Info(ctx, "All services stopped gracefully")
	fmt.Println("Server Stopped")
}
