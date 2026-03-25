// Package clients contains HTTP clients for all upstream APIs.
//
// Each client:
//   - Accepts a base URL so tests can inject a stub server.
//   - Uses an injected http.Client so timeouts are controlled by the caller.
//   - Returns only the fields the dashboard actually needs.
package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// CountryInfo holds the fields we extract from the REST Countries API.
type CountryInfo struct {
	Name        string
	Capital     string
	Currencies  []string
	Coordinates [2]float64 // [latitude, longitude]
	Population  int64
	Area        float64 // km²
}

// CountriesClient fetches country metadata.
type CountriesClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewCountriesClient creates a CountriesClient.
func NewCountriesClient(baseURL string, httpClient *http.Client) *CountriesClient {
	return &CountriesClient{baseURL: baseURL, httpClient: httpClient}
}

type countriesAPIResponse struct {
	Name struct {
		Common string `json:"common"`
	} `json:"name"`
	Capital    []string       `json:"capital"`
	Currencies map[string]any `json:"currencies"`
	Latlng     []float64      `json:"latlng"`
	Population int64          `json:"population"`
	Area       float64        `json:"area"`
}

// GetByISO fetches country data by 2-letter ISO code (e.g. "NO").
func (c *CountriesClient) GetByISO(ctx context.Context, isoCode string) (CountryInfo, error) {
	url := fmt.Sprintf("%s/alpha/%s", c.baseURL, isoCode)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return CountryInfo{}, fmt.Errorf("countries: build request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return CountryInfo{}, fmt.Errorf("countries: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return CountryInfo{}, fmt.Errorf("countries: unexpected status %d for %s", resp.StatusCode, isoCode)
	}

	var raw []countriesAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return CountryInfo{}, fmt.Errorf("countries: decode response: %w", err)
	}
	if len(raw) == 0 {
		return CountryInfo{}, fmt.Errorf("countries: no data for %s", isoCode)
	}

	r := raw[0]

	info := CountryInfo{
		Name:       r.Name.Common,
		Population: r.Population,
		Area:       r.Area,
	}

	if len(r.Capital) > 0 {
		info.Capital = r.Capital[0]
	}

	for code := range r.Currencies {
		info.Currencies = append(info.Currencies, code)
	}

	if len(r.Latlng) >= 2 {
		info.Coordinates = [2]float64{r.Latlng[0], r.Latlng[1]}
	}

	return info, nil
}
