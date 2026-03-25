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

func probe(client *http.Client, url string) int {
	resp, err := client.Get(url)
	if err != nil {
		return 0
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
		MeteoAPI:     probe(s.httpClient, s.meteoURL+"/forecast?latitude=0&longitude=0&hourly=temperature_2m"),
		OpenAQAPI:    probe(s.httpClient, s.openAQURL+"/measurements?limit=1"),
		NominatimAPI: probe(s.httpClient, s.nominatimURL+"/search?q=Oslo&format=json&limit=1"),
		CurrencyAPI:  probe(s.httpClient, s.currencyURL+"?base=NOK"),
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
