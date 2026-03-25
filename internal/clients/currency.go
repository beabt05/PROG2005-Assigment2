package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// CurrencyClient fetches exchange rates from the course Currency API.
type CurrencyClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewCurrencyClient creates a CurrencyClient.
func NewCurrencyClient(baseURL string, httpClient *http.Client) *CurrencyClient {
	return &CurrencyClient{baseURL: baseURL, httpClient: httpClient}
}

type currencyAPIResponse struct {
	Base  string             `json:"base"`
	Rates map[string]float64 `json:"rates"`
}

// GetRates fetches exchange rates from baseCurrency to each of targetCurrencies.
func (c *CurrencyClient) GetRates(ctx context.Context, baseCurrency string, targetCurrencies []string) (map[string]float64, error) {
	if len(targetCurrencies) == 0 {
		return map[string]float64{}, nil
	}

	targets := make([]string, len(targetCurrencies))
	for i, t := range targetCurrencies {
		targets[i] = "target=" + strings.ToUpper(t)
	}
	url := fmt.Sprintf(
		"%s?base=%s&%s",
		c.baseURL,
		strings.ToUpper(baseCurrency),
		strings.Join(targets, "&"),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("currency: build request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("currency: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("currency: unexpected status %d", resp.StatusCode)
	}

	var raw currencyAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("currency: decode response: %w", err)
	}

	result := make(map[string]float64, len(targetCurrencies))
	for _, t := range targetCurrencies {
		upper := strings.ToUpper(t)
		if rate, ok := raw.Rates[upper]; ok {
			result[upper] = rate
		}
	}

	return result, nil
}
