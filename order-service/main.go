package main

import (
	"context"
	"fmt"
	"log"

	"github.com/GetLivreru/order-service/internal/app/config"
	rhealth "github.com/GetLivreru/order-service/internal/app/handler/http/health"
	rprocessor "github.com/GetLivreru/order-service/internal/app/processor/http"
	rcpostgres "github.com/GetLivreru/order-service/internal/app/repository/conn/postgres"
)

func main() {
	config.Load()

	// run is separate from main so that its defers execute before log.Fatalf exits.
	if err := run(context.Background(), config.Root); err != nil {
		log.Fatalf("Application failed: %v", err)
	}
}

func run(ctx context.Context, cfg config.Config) error {
	client, err := rcpostgres.NewClient(ctx, cfg.Repository.Postgres)
	if err != nil {
		return fmt.Errorf("failed to connect to postgres: %w", err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			log.Printf("Failed to close postgres connection: %v", err)
		}
	}()
	log.Printf("Connected to database: %s", cfg.Repository.Postgres.Name)

	return rprocessor.NewHTTP(rhealth.NewHandler(), cfg.Processor.WebServer).Serve()
}
