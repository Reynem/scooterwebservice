package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	service "scooterwebservice/internal/services/payment"
	client "scooterwebservice/internal/transport/grpc/payment/client"
	kafkaConsumer "scooterwebservice/internal/transport/kafka"
	kafkaAdapter "scooterwebservice/internal/transport/kafka/payment"
	"scooterwebservice/pkg/logger"

	"scooterwebservice/internal/services/payment/config"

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

	userAddr := fmt.Sprintf("%s:%d", cfg.UserServiceHost, cfg.UserServicePort)
	lg.Info(ctx, "connecting to user service", logger.StringField("user, address", userAddr))
	userConn, err := grpc.NewClient(userAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		lg.Fatal(ctx, "failed to connect to UserService", logger.StringField("err", err.Error()))
	}

	defer userConn.Close()

	userClient := client.NewUserClient(userConn)

	paymentService := service.NewPaymentService(userClient)

	wg := sync.WaitGroup{}

	tripPaymentConsumer := kafkaConsumer.NewConsumer(
		cfg.KafkaConfig.Brokers,
		cfg.KafkaConfig.GroupID,
		cfg.KafkaConfig.Topics.TripEvents,
		kafkaAdapter.NewTripPaymentHandler(paymentService),
	)

	wg.Add(1)
	go func() {
		defer wg.Done()
		lg.Info(ctx, "Starting Kafka consumer on topic trip-events (payment)")
		if err := tripPaymentConsumer.Run(ctx); err != nil {
			lg.Error(
				ctx,
				"Payment consumer stopped with error",
				logger.StringField("err", err.Error()),
			)
		}
	}()

	// --- Graceful shutdown ---
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	lg.Info(ctx, "Graceful shutdown in progress...")

	lg.Info(ctx, "Stopping Kafka consumers by cancelling context")
	cancel()

	lg.Info(ctx, "Waiting for services to finish...")
	wg.Wait()

	lg.Info(ctx, "All services stopped gracefully")
	lg.Info(ctx, "Payment service stopped")
}
