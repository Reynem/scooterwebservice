package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	repos "scooterwebservice/internal/repositories/rating"
	"scooterwebservice/internal/services/rating"
	"scooterwebservice/internal/services/rating/config"
	srv "scooterwebservice/internal/transport/grpc/rating"
	"scooterwebservice/internal/transport/kafka"
	cons "scooterwebservice/internal/transport/kafka/rating"
	"scooterwebservice/pkg/cache"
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

	repo := repos.NewPostgresRepository(db.Pool)

	cache, err := cache.NewRedis(cfg.RedisConfig)
	if err != nil {
		lg.Fatal(ctx, "failed to connect to redis", logger.StringField("err", err.Error()))
		return
	}

	caching := repos.NewCacheRatingRepository(repo, cache)

	svc := rating.NewRatingService(caching)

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

	consumer := kafka.NewConsumer(
		cfg.KafkaConfig.Brokers,
		cfg.KafkaConfig.GroupID,
		cfg.KafkaConfig.Topics.RatingEvents,
		cons.NewRateEventConsumer(svc),
	)

	go func() {
		defer wg.Done()
		lg.Info(ctx, "Starting Kafka consumer on topic "+cfg.KafkaConfig.Topics.RatingEvents)

		if err := consumer.Run(ctx); err != nil {
			lg.Fatal(ctx, "Kafka consumer error", logger.StringField("err", err.Error()))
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
	caching.Close()
	db.Close()
	lg.Info(ctx, "Database closed")

	wg.Wait()
	lg.Info(ctx, "All services stopped gracefully")
	fmt.Println("Server Stopped")
}
