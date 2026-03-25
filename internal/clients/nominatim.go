package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// GeoCoordinates is a resolved latitude/longitude pair.
type GeoCoordinates struct {
	Lat float64
	Lon float64
}

// NominatimClient resolves place names to coordinates via OpenStreetMap Nominatim.
type NominatimClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewNominatimClient creates a NominatimClient.
func NewNominatimClient(baseURL string, httpClient *http.Client) *NominatimClient {
	return &NominatimClient{baseURL: baseURL, httpClient: httpClient}
}

type nominatimResult struct {
	Lat string `json:"lat"`
	Lon string `json:"lon"`
}

// GeocodeCapital resolves a capital city name to coordinates.
func (c *NominatimClient) GeocodeCapital(ctx context.Context, capital, countryCode string) (GeoCoordinates, error) {
	url := fmt.Sprintf(
		"%s/search?q=%s&countrycodes=%s&format=json&limit=1",
		c.baseURL, capital, countryCode,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return GeoCoordinates{}, fmt.Errorf("nominatim: build request: %w", err)
	}
	req.Header.Set("User-Agent", "envdash-assignment/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return GeoCoordinates{}, fmt.Errorf("nominatim: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return GeoCoordinates{}, fmt.Errorf("nominatim: unexpected status %d", resp.StatusCode)
	}

	var results []nominatimResult
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return GeoCoordinates{}, fmt.Errorf("nominatim: decode response: %w", err)
	}
	if len(results) == 0 {
		return GeoCoordinates{}, fmt.Errorf("nominatim: no results for %q", capital)
	}

	lat, err := strconv.ParseFloat(results[0].Lat, 64)
	if err != nil {
		return GeoCoordinates{}, fmt.Errorf("nominatim: parse lat: %w", err)
	}
	lon, err := strconv.ParseFloat(results[0].Lon, 64)
	if err != nil {
		return GeoCoordinates{}, fmt.Errorf("nominatim: parse lon: %w", err)
	}

	return GeoCoordinates{Lat: lat, Lon: lon}, nil
}
