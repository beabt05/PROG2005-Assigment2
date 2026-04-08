package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// AirQualityData holds aggregated PM readings from nearby stations.
type AirQualityData struct {
	PM25  float64
	PM10  float64
	Found bool
}

// OpenAQClient fetches air quality data from the OpenAQ v3 API.
type OpenAQClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewOpenAQClient creates an OpenAQClient.
func NewOpenAQClient(baseURL, apiKey string, httpClient *http.Client) *OpenAQClient {
	return &OpenAQClient{baseURL: baseURL, apiKey: apiKey, httpClient: httpClient}
}

// openAQMeasurementsResponse matches the /v3/measurements endpoint response.
type openAQMeasurementsResponse struct {
	Results []struct {
		Parameter string  `json:"parameter"`
		Value     float64 `json:"value"`
	} `json:"results"`
}

// GetAirQuality fetches the latest PM2.5 and PM10 measurements near the given
// coordinates using the /v3/measurements endpoint which is more reliable than /locations.
func (c *OpenAQClient) GetAirQuality(ctx context.Context, lat, lon float64) (AirQualityData, error) {
	// Use measurements endpoint with country bounding box approach.
	// We fetch recent pm25 and pm10 measurements within a 0.5 degree box.
	url := fmt.Sprintf(
		"%s/measurements?coordinates=%f,%f&radius=25000&parameter=pm25&parameter=pm10&limit=100&order_by=datetime&sort=desc",
		c.baseURL, lat, lon,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return AirQualityData{}, fmt.Errorf("openaq: build request: %w", err)
	}

	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return AirQualityData{}, fmt.Errorf("openaq: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return AirQualityData{}, fmt.Errorf("openaq: unexpected status %d", resp.StatusCode)
	}

	var raw openAQMeasurementsResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return AirQualityData{}, fmt.Errorf("openaq: decode response: %w", err)
	}

	if len(raw.Results) == 0 {
		return AirQualityData{Found: false}, nil
	}

	var pm25Sum, pm10Sum float64
	var pm25Count, pm10Count int

	for _, r := range raw.Results {
		switch r.Parameter {
		case "pm25":
			pm25Sum += r.Value
			pm25Count++
		case "pm10":
			pm10Sum += r.Value
			pm10Count++
		}
	}

	data := AirQualityData{Found: true}
	if pm25Count > 0 {
		data.PM25 = pm25Sum / float64(pm25Count)
	}
	if pm10Count > 0 {
		data.PM10 = pm10Sum / float64(pm10Count)
	}
	return data, nil
}
