package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseURL     string
	ServerPort      string
	TrackerInterval time.Duration
}

func Load() *Config {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL environment variable is not set")
	}

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	intervalStr := os.Getenv("TRACKER_INTERVAL_SECONDS")
	if intervalStr == "" {
		intervalStr = "30" // default to 30 seconds
	}
	intervalSec, err := strconv.Atoi(intervalStr)
	if err != nil {
		log.Fatalf("Invalid TRACKER_INTERVAL_SECONDS: %v", err)
	}

	return &Config{
		DatabaseURL:     dbURL,
		ServerPort:      ":" + port,
		TrackerInterval: time.Duration(intervalSec) * time.Second,
	}
}
