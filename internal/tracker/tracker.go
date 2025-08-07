package tracker

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	db "github.com/orenvadi/affarm-test-task/internal/db/generated"

	"github.com/orenvadi/affarm-test-task/internal/client"

	"github.com/jackc/pgx/v5/pgtype"
)

type PriceTracker struct {
	db             db.Querier
	client         *client.CoinGeckoClient
	interval       time.Duration
	activeTrackers map[string]chan struct{}
	mu             sync.RWMutex
}

func NewPriceTracker(db db.Querier, client *client.CoinGeckoClient, interval time.Duration) *PriceTracker {
	return &PriceTracker{
		db:             db,
		client:         client,
		interval:       interval,
		activeTrackers: make(map[string]chan struct{}),
	}
}

// loads watched currencies from db and starts tracking them.
func (t *PriceTracker) LoadAndStartExisting(ctx context.Context) {
	log.Println("Loading existing watched currencies from the database...")
	currencies, err := t.db.ListWatchedCurrencies(ctx)
	if err != nil {
		log.Printf("Error loading watched currencies: %v", err)
		return
	}

	for _, currency := range currencies {
		t.StartTracking(ctx, currency.CoinID)
	}
	log.Printf("Started tracking for %d existing currencies.", len(currencies))
}

// starts a new goroutine to track a currency's price.
func (t *PriceTracker) StartTracking(ctx context.Context, coinID string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if _, exists := t.activeTrackers[coinID]; exists {
		log.Printf("Tracker for %s is already running.", coinID)
		return
	}

	stopChan := make(chan struct{})
	t.activeTrackers[coinID] = stopChan

	go t.track(coinID, stopChan)
	log.Printf("Started tracking price for %s.", coinID)
}

// stops the goroutine for a specific currency.
func (t *PriceTracker) StopTracking(coinID string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if stopChan, exists := t.activeTrackers[coinID]; exists {
		close(stopChan)
		delete(t.activeTrackers, coinID)
		log.Printf("Stopped tracking price for %s.", coinID)
	}
}

// main tracking loop for a single currency.
func (t *PriceTracker) track(coinID string, stopChan chan struct{}) {
	ticker := time.NewTicker(t.interval)
	defer ticker.Stop()

	// fetch immediately on start
	t.fetchAndStorePrice(context.Background(), coinID)

	for {
		select {
		case <-ticker.C:
			t.fetchAndStorePrice(context.Background(), coinID)
		case <-stopChan:
			log.Printf("Stopping tracker goroutine for %s.", coinID)
			return
		}
	}
}

func (t *PriceTracker) fetchAndStorePrice(ctx context.Context, coinID string) {
	price, err := t.client.FetchPrice(ctx, coinID)
	if err != nil {
		log.Printf("Error fetching price for %s: %v", coinID, err)
		return
	}

	pgPrice := pgtype.Numeric{}
	err = pgPrice.Scan(fmt.Sprintf("%f", price))
	if err != nil {
		log.Printf("Error converting price to numeric for %s: %v", coinID, err)
		return
	}

	params := db.RecordPriceParams{
		CoinID:    coinID,
		PriceUsd:  pgPrice,
		Timestamp: pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}

	_, err = t.db.RecordPrice(ctx, params)
	if err != nil {
		log.Printf("Error recording price for %s: %v", coinID, err)
		return
	}
	log.Printf("Successfully recorded price for %s: $%.2f", coinID, price)
}
