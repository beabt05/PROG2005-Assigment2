package service

import (
	"context"
	"net/http"
	"time"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/store"
)

// StatusService probes all upstream APIs and the notification DB.
type StatusService struct {
	countriesURL string
	meteoURL     string
	openAQURL    string
	nominatimURL string
	currencyURL  string
	notifStore   store.NotificationStore
	httpClient   *http.Client
	startTime    time.Time
	version      string
}

// NewStatusService creates a StatusService.
func NewStatusService(
	countriesURL, meteoURL, openAQURL, nominatimURL, currencyURL string,
	notifStore store.NotificationStore,
	version string,
) *StatusService {
	return &StatusService{
		countriesURL: countriesURL,
		meteoURL:     meteoURL,
		openAQURL:    openAQURL,
		nominatimURL: nominatimURL,
		currencyURL:  currencyURL,
		notifStore:   notifStore,
		httpClient:   &http.Client{Timeout: 5 * time.Second},
		startTime:    time.Now(),
		version:      version,
	}
}

// probe makes a GET request and returns the HTTP status code.
// Sets a User-Agent header which is required by Nominatim.
// Returns 503 if the request fails entirely.
func probe(client *http.Client, url string) int {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return http.StatusServiceUnavailable
	}
	req.Header.Set("User-Agent", "EnvDash/1.0 (ntnu-prog2005)")

	resp, err := client.Do(req)
	if err != nil {
		return http.StatusServiceUnavailable
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

// StatusResult holds probed status codes and computed fields.
type StatusResult struct {
	CountriesAPI   int
	MeteoAPI       int
	OpenAQAPI      int
	NominatimAPI   int
	CurrencyAPI    int
	NotificationDB int
	Webhooks       int
	Version        string
	Uptime         int64
}

// Get probes all upstreams and counts notifications.
func (s *StatusService) Get(ctx context.Context) StatusResult {
	result := StatusResult{
		CountriesAPI: probe(s.httpClient, s.countriesURL+"/all?fields=name"),
		MeteoAPI:     probe(s.httpClient, s.meteoURL+"/forecast?latitude=59.91&longitude=10.75&hourly=temperature_2m&forecast_days=1"),
		OpenAQAPI:    probe(s.httpClient, s.openAQURL+"/parameters"),
		NominatimAPI: probe(s.httpClient, s.nominatimURL+"/search?q=Oslo&format=json&limit=1"),
		CurrencyAPI:  probe(s.httpClient, s.currencyURL+"/NOK"),
		Version:      s.version,
		Uptime:       int64(time.Since(s.startTime).Seconds()),
	}

	count, err := s.notifStore.Count(ctx)
	if err == nil {
		result.NotificationDB = http.StatusOK
		result.Webhooks = count
	} else {
		result.NotificationDB = http.StatusInternalServerError
	}

	return result
}
