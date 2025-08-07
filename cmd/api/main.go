package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/orenvadi/affarm-test-task/internal/api"
	"github.com/orenvadi/affarm-test-task/internal/client"
	"github.com/orenvadi/affarm-test-task/internal/config"
	"github.com/orenvadi/affarm-test-task/internal/database"
	db "github.com/orenvadi/affarm-test-task/internal/db/generated"
	"github.com/orenvadi/affarm-test-task/internal/tracker"
)

// @title Crypto Tracker API
// @version 1.0
// @description This is a microservice to collect, store, and display cryptocurrency values.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /
func main() {
	cfg := config.Load()

	dbpool := database.Connect(cfg.DatabaseURL)
	defer dbpool.Close()
	queries := db.New(dbpool)

	cgClient := client.NewCoinGeckoClient()
	priceTracker := tracker.NewPriceTracker(queries, cgClient, cfg.TrackerInterval)

	// start tracking
	go priceTracker.LoadAndStartExisting(context.Background())

	handlers := &api.Handlers{
		DB:      queries,
		Tracker: priceTracker,
	}
	router := api.NewRouter(handlers)

	server := &http.Server{
		Addr:    cfg.ServerPort,
		Handler: router,
	}

	// Graceful shutdown
	go func() {
		log.Printf("Server starting on port %s", cfg.ServerPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Could not listen on %s: %v\n", cfg.ServerPort, err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown failed: %+v", err)
	}

	log.Println("Server gracefully stopped")
}
