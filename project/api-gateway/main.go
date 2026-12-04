package main

import (
	"log"
	"net/http"
	"os"

	authclient "api-gateway/internal/auth"
	grpcclient "api-gateway/internal/grpc"
)

func main() {
	ledgerAddr := os.Getenv("LEDGER_GRPC_ADDR")
	if ledgerAddr == "" {
		ledgerAddr = "localhost:50051"
	}

	ledgerClient, err := grpcclient.NewClient(ledgerAddr)
	if err != nil {
		log.Fatalf("failed to initialize ledger client: %v", err)
	}
	defer ledgerClient.Close()

	authAddr := os.Getenv("AUTH_GRPC_ADDR")
	if authAddr == "" {
		authAddr = "localhost:50052"
	}

	authGRPCClient, err := authclient.NewClient(authAddr)
	if err != nil {
		log.Fatalf("failed to initialize auth client: %v", err)
	}
	defer authGRPCClient.Close()

	server := NewServer(ledgerClient)
	authHandler := NewAuthHandler(authGRPCClient)
	router := NewRouter(server, authHandler)

	log.Println("Gateway listening on :8080")

	if err := http.ListenAndServe(":8080", router.SetupRoutes()); err != nil {
		log.Fatalf("Gateway server failed: %v", err)
	}
}
