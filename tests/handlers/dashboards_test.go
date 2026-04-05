package handlers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/cache"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/clients"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/handlers"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/service"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/store"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/webhooks"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/tests/fakes"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/tests/stubs"
)

// ---- Upstream stub fixtures ------------------------------------------------

// countriesBody is the minimal shape CountriesClient.GetByISO expects.
// Declared as a package-level var so it is shared across dashboard tests.
var countriesBody = []map[string]any{
	{
		"name":       map[string]any{"common": "Norway"},
		"capital":    []string{"Oslo"},
		"currencies": map[string]any{"NOK": map[string]any{}},
		"latlng":     []float64{62.0, 10.0},
		"population": 5400000,
		"area":       385207.0,
	},
}

var meteoBody = map[string]any{
	"hourly": map[string]any{
		"temperature_2m": repeat(20.0, 24),
		"precipitation":  repeat(0.5, 24),
	},
}

var openAQBody = map[string]any{
	"results": []map[string]any{
		{"parameter": "pm25", "value": 10.0},
		{"parameter": "pm10", "value": 20.0},
	},
}

var nominatimBody = []map[string]any{
	{"lat": "59.9139", "lon": "10.7522"},
}

var currencyBody = map[string]any{
	"rates": map[string]any{"EUR": 0.087, "USD": 0.093},
}

// repeat returns a slice of n copies of v.
func repeat(v float64, n int) []float64 {
	s := make([]float64, n)
	for i := range s {
		s[i] = v
	}
	return s
}

// ---- In-memory cache store for tests ---------------------------------------

// memCacheStore is a trivial in-memory CacheStore that never expires entries.
// It satisfies store.CacheStore and makes the cache transparent in tests.
type memCacheStore struct {
	data map[string]string
}

func newMemCacheStore() store.CacheStore {
	return &memCacheStore{data: map[string]string{}}
}

func (m *memCacheStore) Get(_ context.Context, key string) (string, error) {
	v, ok := m.data[key]
	if !ok {
		return "", store.ErrNotFound
	}
	return v, nil
}

func (m *memCacheStore) Set(_ context.Context, key, data string, _ time.Duration) error {
	m.data[key] = data
	return nil
}

func (m *memCacheStore) PurgeOlderThan(_ context.Context, _ time.Duration) error {
	return nil
}

// ---- Dashboard handler builder ---------------------------------------------

// dashboardHandlerWithStubs builds a DashboardHandler wired to stub HTTP
// servers for all five upstream APIs.
//
// Pass nil for any stub server to use the default fixture.
// Default stubs are registered for t.Cleanup automatically.
func dashboardHandlerWithStubs(
	t *testing.T,
	regStore *fakes.RegistrationStore,
	notifStore *fakes.NotificationStore,
	countriesStub *httptest.Server,
	meteoStub *httptest.Server,
	openAQStub *httptest.Server,
	nominatimStub *httptest.Server,
	currencyStub *httptest.Server,
) *handlers.DashboardHandler {
	t.Helper()

	httpClient := &http.Client{Timeout: 5 * time.Second}

	// resolve returns the provided stub if non-nil; otherwise it starts and
	// registers a default stub for cleanup.
	resolve := func(provided *httptest.Server, def *httptest.Server) *httptest.Server {
		if provided != nil {
			return provided
		}
		t.Cleanup(def.Close)
		return def
	}

	cSrv := resolve(countriesStub, stubs.CountriesServer(http.StatusOK, countriesBody))
	mSrv := resolve(meteoStub, stubs.MeteoServer(http.StatusOK, meteoBody))
	aqSrv := resolve(openAQStub, stubs.OpenAQServer(http.StatusOK, openAQBody))
	nSrv := resolve(nominatimStub, stubs.NominatimServer(http.StatusOK, nominatimBody))
	curSrv := resolve(currencyStub, stubs.CurrencyServer(http.StatusOK, currencyBody))

	cacheMgr := cache.NewManager(newMemCacheStore())
	dispatcher := webhooks.NewDispatcher(notifStore, httpClient)

	svc := service.NewDashboardService(service.DashboardDeps{
		RegStore:   regStore,
		NotifStore: notifStore,
		CacheMgr:   cacheMgr,
		Countries:  clients.NewCountriesClient(cSrv.URL, httpClient),
		Meteo:      clients.NewMeteoClient(mSrv.URL, httpClient),
		Nominatim:  clients.NewNominatimClient(nSrv.URL, httpClient),
		OpenAQ:     clients.NewOpenAQClient(aqSrv.URL, "", httpClient),
		Currency:   clients.NewCurrencyClient(curSrv.URL, httpClient),
		Dispatcher: dispatcher,
	})

	return handlers.NewDashboardHandler(svc)
}

// dashRouter wires only the dashboard route.
func dashRouter(h *handlers.DashboardHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /dashboards/{id}", h.HandleGetOne)
	return mux
}

// ---- Tests -----------------------------------------------------------------

func TestHandlerDashboard_GetOne_NotFound(t *testing.T) {
	fs := fakes.NewRegistrationStore()
	ns := fakes.NewNotificationStore()

	h := dashboardHandlerWithStubs(t, fs, ns, nil, nil, nil, nil, nil)
	srv := httptest.NewServer(dashRouter(h))
	defer srv.Close()

	resp := doJSON(t, srv, http.MethodGet, "/dashboards/nonexistent", nil)
	defer resp.Body.Close()

	assertStatus(t, resp, http.StatusNotFound)
	assertContentTypeJSON(t, resp)
	assertErrorBody(t, resp, "")
}

func TestHandlerDashboard_GetOne_AllFeatures(t *testing.T) {
	fs := fakes.NewRegistrationStore()
	ns := fakes.NewNotificationStore()

	id := fs.Seed(models.Registration{
		ID:      "reg1",
		Country: "Norway",
		ISOCode: "NO",
		Features: models.RegistrationFeatures{
			Temperature:      true,
			Precipitation:    true,
			AirQuality:       true,
			Capital:          true,
			Coordinates:      true,
			Population:       true,
			Area:             true,
			TargetCurrencies: []string{"EUR", "USD"},
		},
		LastChange: "20240101 12:00",
	})

	h := dashboardHandlerWithStubs(t, fs, ns, nil, nil, nil, nil, nil)
	srv := httptest.NewServer(dashRouter(h))
	defer srv.Close()

	resp := doJSON(t, srv, http.MethodGet, "/dashboards/"+id, nil)
	defer resp.Body.Close()

	assertStatus(t, resp, http.StatusOK)
	assertContentTypeJSON(t, resp)

	var dash models.DashboardResponse
	mustDecode(t, resp, &dash)

	if dash.Country != "Norway" {
		t.Errorf("expected country Norway, got %q", dash.Country)
	}
	if dash.ISOCode != "NO" {
		t.Errorf("expected isoCode NO, got %q", dash.ISOCode)
	}
	if dash.LastRetrieval == "" {
		t.Error("expected non-empty LastRetrieval")
	}
	if dash.Features.Temperature == nil {
		t.Error("expected temperature to be present")
	}
	if dash.Features.Precipitation == nil {
		t.Error("expected precipitation to be present")
	}
	if dash.Features.Capital == nil {
		t.Error("expected capital to be present")
	}
	if dash.Features.Coordinates == nil {
		t.Error("expected coordinates to be present")
	}
	if dash.Features.Population == nil {
		t.Error("expected population to be present")
	}
	if dash.Features.Area == nil {
		t.Error("expected area to be present")
	}
}

func TestHandlerDashboard_GetOne_PartialFeatures(t *testing.T) {
	// Only capital and population enabled — temperature/AQ should be absent
	// because pointer fields with omitempty will be nil.
	fs := fakes.NewRegistrationStore()
	ns := fakes.NewNotificationStore()

	id := fs.Seed(models.Registration{
		ID:      "reg2",
		Country: "Norway",
		ISOCode: "NO",
		Features: models.RegistrationFeatures{
			Capital:    true,
			Population: true,
		},
		LastChange: "20240101 12:00",
	})

	h := dashboardHandlerWithStubs(t, fs, ns, nil, nil, nil, nil, nil)
	srv := httptest.NewServer(dashRouter(h))
	defer srv.Close()

	resp := doJSON(t, srv, http.MethodGet, "/dashboards/"+id, nil)
	defer resp.Body.Close()

	assertStatus(t, resp, http.StatusOK)

	var dash models.DashboardResponse
	mustDecode(t, resp, &dash)

	if dash.Features.Capital == nil {
		t.Error("expected capital feature")
	}
	if dash.Features.Population == nil {
		t.Error("expected population feature")
	}
	if dash.Features.Temperature != nil {
		t.Error("temperature should be absent (feature disabled)")
	}
	if dash.Features.AirQuality != nil {
		t.Error("air quality should be absent (feature disabled)")
	}
}

func TestHandlerDashboard_GetOne_CountriesAPIDown(t *testing.T) {
	// When the countries API returns 500 the handler still returns 200 —
	// upstream errors become missing fields, not 5xx responses.
	fs := fakes.NewRegistrationStore()
	ns := fakes.NewNotificationStore()

	id := fs.Seed(models.Registration{
		ID:         "reg3",
		Country:    "Norway",
		ISOCode:    "NO",
		Features:   models.RegistrationFeatures{Capital: true},
		LastChange: "20240101 12:00",
	})

	badCountries := stubs.CountriesServer(http.StatusInternalServerError, `{"error":"upstream down"}`)
	defer badCountries.Close()

	h := dashboardHandlerWithStubs(t, fs, ns, badCountries, nil, nil, nil, nil)
	srv := httptest.NewServer(dashRouter(h))
	defer srv.Close()

	resp := doJSON(t, srv, http.MethodGet, "/dashboards/"+id, nil)
	defer resp.Body.Close()

	assertStatus(t, resp, http.StatusOK)
}

func TestHandlerDashboard_GetOne_LastRetrievalTimestampFormat(t *testing.T) {
	// LastRetrieval must use the project-wide format "20060102 15:04".
	fs := fakes.NewRegistrationStore()
	ns := fakes.NewNotificationStore()

	id := fs.Seed(models.Registration{
		ID:         "reg4",
		Country:    "Norway",
		ISOCode:    "NO",
		Features:   models.RegistrationFeatures{Capital: true},
		LastChange: "20240101 12:00",
	})

	h := dashboardHandlerWithStubs(t, fs, ns, nil, nil, nil, nil, nil)
	srv := httptest.NewServer(dashRouter(h))
	defer srv.Close()

	resp := doJSON(t, srv, http.MethodGet, "/dashboards/"+id, nil)
	defer resp.Body.Close()
	assertStatus(t, resp, http.StatusOK)

	var dash models.DashboardResponse
	mustDecode(t, resp, &dash)

	if _, err := time.Parse(models.TimestampFormat, dash.LastRetrieval); err != nil {
		t.Errorf("LastRetrieval %q does not match timestamp format %q: %v",
			dash.LastRetrieval, models.TimestampFormat, err)
	}
}

func TestHandlerDashboard_GetOne_ContentType(t *testing.T) {
	fs := fakes.NewRegistrationStore()
	ns := fakes.NewNotificationStore()
	id := fs.Seed(models.Registration{
		ID: "reg5", Country: "Norway", ISOCode: "NO",
		Features:   models.RegistrationFeatures{Capital: true},
		LastChange: "20240101 12:00",
	})

	h := dashboardHandlerWithStubs(t, fs, ns, nil, nil, nil, nil, nil)
	srv := httptest.NewServer(dashRouter(h))
	defer srv.Close()

	resp := doJSON(t, srv, http.MethodGet, "/dashboards/"+id, nil)
	defer resp.Body.Close()
	assertStatus(t, resp, http.StatusOK)
	assertContentTypeJSON(t, resp)
}