package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"auth/db"
	authv1 "auth/gen/auth/v1"
	"auth/internal/repository/postgres"
	"auth/internal/service"
	grpcTransport "auth/internal/transport/grpc"

	"google.golang.org/grpc"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	database, err := db.NewDB(ctx)
	if err != nil {
		return fmt.Errorf("initialize auth database: %w", err)
	}
	defer database.Close()

	userRepository := postgres.NewStorage(database)

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}

	tokenManager, err := service.NewTokenManager(
		jwtSecret,
		24*time.Hour,
	)
	if err != nil {
		return fmt.Errorf("initialize token manager: %w", err)
	}

	var authService service.Auth = service.NewAuthService(
		userRepository,
		tokenManager,
	)
	listener, err := net.Listen("tcp", ":50052")
	if err != nil {
		return fmt.Errorf("listen on port 50052: %w", err)
	}
	defer listener.Close()

	grpcServer := grpc.NewServer()

	authHandler := grpcTransport.NewServer(authService)
	authv1.RegisterAuthServiceServer(grpcServer, authHandler)

	log.Println("Auth gRPC server started on :50052")

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- grpcServer.Serve(listener)
	}()

	select {
	case err := <-serveErr:
		if err != nil {
			return fmt.Errorf("Auth gRPC server failed: %w", err)
		}
	case <-ctx.Done():
		log.Println("Shutting down Auth gRPC server...")
		grpcServer.GracefulStop()
	}

	log.Println("Auth gRPC server stopped")
	return nil
}
