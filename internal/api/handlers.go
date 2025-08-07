package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	db "github.com/orenvadi/affarm-test-task/internal/db/generated"
	"github.com/orenvadi/affarm-test-task/internal/tracker"

	"github.com/jackc/pgx/v5/pgtype"
)

type Handlers struct {
	DB      db.Querier
	Tracker *tracker.PriceTracker
}

type CurrencyRequest struct {
	CoinID string `json:"coin"` // "bitcoin", "ethereum"...
}

type PriceRequest struct {
	CoinID    string `json:"coin"`
	Timestamp int64  `json:"timestamp"`
}

type PriceResponse struct {
	CoinID    string    `json:"coin"`
	PriceUSD  string    `json:"price_usd"`
	Timestamp time.Time `json:"timestamp"`
}

// AddCurrency godoc
// @Summary Add a cryptocurrency to the watchlist
// @Description Adds a new cryptocurrency to the watchlist and starts tracking its price.
// @Tags currency
// @Accept  json
// @Produce  json
// @Param   currency  body      CurrencyRequest  true  "Currency to Add"
// @Success 202 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /currency/add [post]
func (h *Handlers) AddCurrency(w http.ResponseWriter, r *http.Request) {
	var req CurrencyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}
	if req.CoinID == "" {
		http.Error(w, `{"error": "coin is a required field"}`, http.StatusBadRequest)
		return
	}

	// check if already exists to prevent duplicate key error, or use ON CONFLICT DO NOTHING in SQL
	_, err := h.DB.GetWatchedCurrency(r.Context(), req.CoinID)
	if err == nil {
		// already exists, just ensure tracker is running
		h.Tracker.StartTracking(r.Context(), req.CoinID)
		respondJSON(w, http.StatusOK, map[string]string{"message": "currency already watched, tracker (re)started"})
		return
	}

	_, err = h.DB.AddWatchedCurrency(r.Context(), req.CoinID)
	if err != nil {
		log.Printf("Error adding currency to DB: %v", err)
		http.Error(w, `{"error": "failed to add currency"}`, http.StatusInternalServerError)
		return
	}

	h.Tracker.StartTracking(r.Context(), req.CoinID)
	respondJSON(w, http.StatusAccepted, map[string]string{"message": "currency added to watchlist and tracking started"})
}

// RemoveCurrency godoc
// @Summary Remove a cryptocurrency from the watchlist
// @Description Removes a cryptocurrency from the watchlist and stops tracking its price.
// @Tags currency
// @Accept  json
// @Produce  json
// @Param   currency  body      CurrencyRequest  true  "Currency to Remove"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /currency/remove [post]
func (h *Handlers) RemoveCurrency(w http.ResponseWriter, r *http.Request) {
	var req CurrencyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}
	if req.CoinID == "" {
		http.Error(w, `{"error": "coin is a required field"}`, http.StatusBadRequest)
		return
	}

	h.Tracker.StopTracking(req.CoinID)

	err := h.DB.RemoveWatchedCurrency(r.Context(), req.CoinID)
	if err != nil {
		log.Printf("Error removing currency from DB: %v", err)
		http.Error(w, `{"error": "failed to remove currency"}`, http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "currency removed from watchlist and tracking stopped"})
}

// GetPrice godoc
// @Summary Get the price of a cryptocurrency at a specific time
// @Description Retrieves the price of a watched cryptocurrency from the local database at the closest available timestamp to the one provided.
// @Tags currency
// @Accept  json
// @Produce  json
// @Param   priceRequest  body      PriceRequest  true  "Price Request Info"
// @Success 200 {object} PriceResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /currency/price [post]
func (h *Handlers) GetPrice(w http.ResponseWriter, r *http.Request) {
	var req PriceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}
	if req.CoinID == "" || req.Timestamp == 0 {
		http.Error(w, `{"error": "coin and timestamp are required fields"}`, http.StatusBadRequest)
		return
	}

	targetTime := time.Unix(req.Timestamp, 0)

	params := db.GetPriceAtTimestampParams{
		CoinID:  req.CoinID,
		Column2: pgtype.Timestamptz{Time: targetTime, Valid: true},
	}

	price, err := h.DB.GetPriceAtTimestamp(r.Context(), params)
	if err != nil {
		if err.Error() == "no rows in result set" {
			http.Error(w, `{"error": "no price data found for this currency"}`, http.StatusNotFound)
			return
		}
		log.Printf("Error getting price from DB: %v", err)
		http.Error(w, `{"error": "failed to retrieve price"}`, http.StatusInternalServerError)
		return
	}

	priceStr, _ := price.PriceUsd.Value()

	resp := PriceResponse{
		CoinID:    price.CoinID,
		PriceUSD:  priceStr.(string),
		Timestamp: price.Timestamp.Time,
	}

	respondJSON(w, http.StatusOK, resp)
}

func respondJSON(w http.ResponseWriter, status int, payload any) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(response)
}
