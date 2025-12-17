package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	repos "scooterwebservice/internal/repositories/user"
	"scooterwebservice/internal/services/user"
	"scooterwebservice/internal/services/user/config"
	"scooterwebservice/internal/services/user/jwt"
	grpc "scooterwebservice/internal/transport/grpc/user"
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

	repo := repos.NewUserRepository(db.Pool)

	jwt := jwt.NewJWTManager(cfg.SecretKey)

	service := user.NewUserService(repo, jwt, cfg.SecretInternal)

	wg := sync.WaitGroup{}
	wg.Add(1)

	srv := grpc.NewUserServer(service, cfg.Address, cfg.Port)

	go func() {
		defer wg.Done()
		lg.Info(ctx, "Starting gRPC server on "+cfg.Address+":"+strconv.Itoa(cfg.Port))
		if err := srv.Run(); err != nil {
			lg.Fatal(ctx, "gRPC server error", logger.StringField("err", err.Error()))
			return
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	lg.Info(ctx, "Graceful shutdown in progress...")

	lg.Info(ctx, "Stopping server")
	srv.Stop()

	lg.Info(ctx, "Closing database")
	db.Close()
	lg.Info(ctx, "Database closed")

	wg.Wait()
	lg.Info(ctx, "All services stopped gracefully")
	lg.Info(ctx, "Server Stopped")
}
