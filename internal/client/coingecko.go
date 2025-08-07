package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type CoinGeckoClient struct {
	httpClient *http.Client
}

func NewCoinGeckoClient() *CoinGeckoClient {
	return &CoinGeckoClient{
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// Fetches the current price for a given coin ID
func (c *CoinGeckoClient) FetchPrice(ctx context.Context, coinID string) (float64, error) {
	url := fmt.Sprintf("https://api.coingecko.com/api/v3/simple/price?ids=%s&vs_currencies=usd", coinID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("coingecko API returned non-200 status: %d", resp.StatusCode)
	}

	var result map[string]map[string]float64
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}

	priceData, ok := result[coinID]
	if !ok {
		return 0, fmt.Errorf("coin '%s' not found in API response", coinID)
	}

	price, ok := priceData["usd"]
	if !ok {
		return 0, fmt.Errorf("usd price not found for coin '%s'", coinID)
	}

	return price, nil
}
