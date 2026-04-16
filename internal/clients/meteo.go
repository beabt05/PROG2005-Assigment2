package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// WeatherData holds collect weather values for the dashboard.
type WeatherData struct {
	MeanTemperature   float64
	MeanPrecipitation float64
}

// MeteoClient fetches weather forecasts from Open-Meteo.
type MeteoClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewMeteoClient creates a MeteoClient.
func NewMeteoClient(baseURL string, httpClient *http.Client) *MeteoClient {
	return &MeteoClient{baseURL: baseURL, httpClient: httpClient}
}

type meteoAPIResponse struct {
	Hourly struct {
		Temperature2m []float64 `json:"temperature_2m"`
		Precipitation []float64 `json:"precipitation"`
	} `json:"hourly"`
}

// GetWeather fetches hourly forecast data and returns mean temperature and precipitation
// across all forecast entries.
func (c *MeteoClient) GetWeather(ctx context.Context, lat, lon float64) (WeatherData, error) {
	url := fmt.Sprintf(
		"%s/forecast?latitude=%.4f&longitude=%.4f&hourly=temperature_2m,precipitation",
		c.baseURL, lat, lon,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return WeatherData{}, fmt.Errorf("meteo: build request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return WeatherData{}, fmt.Errorf("meteo: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return WeatherData{}, fmt.Errorf("meteo: unexpected status %d", resp.StatusCode)
	}

	var raw meteoAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return WeatherData{}, fmt.Errorf("meteo: decode response: %w", err)
	}

	return WeatherData{
		MeanTemperature:   mean(raw.Hourly.Temperature2m),
		MeanPrecipitation: mean(raw.Hourly.Precipitation),
	}, nil
}

// mean returns the arithmetic mean of a slice, or 0 for an empty slice.
func mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}
