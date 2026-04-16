package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// AirQualityData holds collected PM readings from nearby stations.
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

// locationResponse matches the /v3/locations response.
// We extract sensor IDs and their parameter names from the location.
type locationResponse struct {
	Results []struct {
		ID      int `json:"id"`
		Sensors []struct {
			ID        int `json:"id"`
			Parameter struct {
				Name string `json:"name"`
			} `json:"parameter"`
		} `json:"sensors"`
	} `json:"results"`
}

// latestResponse matches the /v3/locations/{id}/latest response.
type latestResponse struct {
	Results []struct {
		Value     float64 `json:"value"`
		SensorsID int     `json:"sensorsId"`
	} `json:"results"`
}

// GetAirQuality fetches PM2.5 and PM10 readings near the given coordinates.
// First is to find nearest station within 25 km and map sensor IDs to parameters.
// Second, it has to get latest measurements and match by sensor ID.

// Returns Found=false (not an error) when no station exists within the radius.
// The spec requires a maximum radius of 50 km; OpenAQ v3 enforces a hard limit of 25 km.
func (c *OpenAQClient) GetAirQuality(ctx context.Context, lat, lon float64) (AirQualityData, error) {

	// First step is to find nearest location within 25 km:
	locURL := fmt.Sprintf(
		"%s/locations?coordinates=%.4f,%.4f&radius=25000&limit=1",
		c.baseURL, lat, lon,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, locURL, nil)
	if err != nil {
		return AirQualityData{}, fmt.Errorf("openaq: build location request: %w", err)
	}
	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return AirQualityData{}, fmt.Errorf("openaq: location request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return AirQualityData{}, fmt.Errorf("openaq: locations returned %d", resp.StatusCode)
	}

	var locData locationResponse
	if err := json.NewDecoder(resp.Body).Decode(&locData); err != nil {
		return AirQualityData{}, fmt.Errorf("openaq: decode locations: %w", err)
	}

	if len(locData.Results) == 0 {
		// No stations found within radius then caller uses sentinel values.
		return AirQualityData{Found: false}, nil
	}

	location := locData.Results[0]

	// Build a map of sensorID which gives parameter name from the location data
	// This is needed because /latest only returns sensorsId and value, not parameter names.
	sensorParams := make(map[int]string)
	for _, s := range location.Sensors {
		sensorParams[s.ID] = s.Parameter.Name
	}

	// Second step is to get latest measurements using /locations/{id}/latest:
	latestURL := fmt.Sprintf(
		"%s/locations/%d/latest",
		c.baseURL, location.ID,
	)

	req2, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return AirQualityData{}, fmt.Errorf("openaq: build latest request: %w", err)
	}
	if c.apiKey != "" {
		req2.Header.Set("X-API-Key", c.apiKey)
	}
	req2.Header.Set("Accept", "application/json")

	resp2, err := c.httpClient.Do(req2)
	if err != nil {
		return AirQualityData{}, fmt.Errorf("openaq: latest request failed: %w", err)
	}
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusOK {
		return AirQualityData{}, fmt.Errorf("openaq: latest returned %d", resp2.StatusCode)
	}

	var latest latestResponse
	if err := json.NewDecoder(resp2.Body).Decode(&latest); err != nil {
		return AirQualityData{}, fmt.Errorf("openaq: decode latest: %w", err)
	}

	if len(latest.Results) == 0 {
		return AirQualityData{Found: false}, nil
	}

	// Match sensor IDs to parameter names and aggregate
	var pm25Sum, pm10Sum float64
	var pm25Count, pm10Count int

	for _, r := range latest.Results {
		paramName := sensorParams[r.SensorsID]
		switch paramName {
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
