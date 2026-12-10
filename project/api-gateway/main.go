package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	authclient "api-gateway/internal/auth"
	grpcclient "api-gateway/internal/grpc"
	"api-gateway/internal/handler"
	"api-gateway/internal/router"
	"api-gateway/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ledgerAddr := os.Getenv("LEDGER_GRPC_ADDR")
	if ledgerAddr == "" {
		ledgerAddr = "localhost:50051"
	}

	ledgerClient, err := grpcclient.NewClient(ledgerAddr)
	if err != nil {
		return err
	}
	defer ledgerClient.Close()

	authAddr := os.Getenv("AUTH_GRPC_ADDR")
	if authAddr == "" {
		authAddr = "localhost:50052"
	}

	authGRPCClient, err := authclient.NewClient(authAddr)
	if err != nil {
		return err
	}
	defer authGRPCClient.Close()

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return errors.New("JWT_SECRET environment variable is required")
	}

	var ledger service.Ledger = ledgerClient
	var auth service.Auth = authGRPCClient

	ledgerHandler := handler.NewServer(ledger)
	authHandler := handler.NewAuthHandler(auth)

	appRouter := router.NewRouter(
		ledgerHandler,
		authHandler,
		jwtSecret,
	)

	httpServer := &http.Server{
		Addr:              ":8080",
		Handler:           appRouter.SetupRoutes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErrors := make(chan error, 1)

	go func() {
		log.Println("Gateway listening on :8080")
		serverErrors <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}

	case <-ctx.Done():
		log.Println("Shutting down gateway...")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		return err
	}

	log.Println("Gateway stopped")

	return nil
}
