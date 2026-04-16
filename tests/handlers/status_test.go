package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/handlers"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/service"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/tests/fakes"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/tests/stubs"
)

// newStatusHandler wires a StatusService against stub upstream servers and a
// fake notification store, then returns the ready-to-use StatusHandler.
//
// Each stub argument may be nil; a nil stub means "use the project default URL"
// (which in test will not be reachable, producing status 0).  Pass a live
// *httptest.Server to get a real HTTP response code.
func newStatusHandler(
	t *testing.T,
	ns *fakes.NotificationStore,
	countriesStub,
	meteoStub,
	openAQStub,
	nominatimStub,
	currencyStub *httptest.Server,
) *handlers.StatusHandler {
	t.Helper()

	urlOf := func(s *httptest.Server, fallback string) string {
		if s != nil {
			return s.URL
		}
		return fallback
	}

	svc := service.NewStatusService(
		urlOf(countriesStub, "http://127.0.0.1:0"),
		urlOf(meteoStub, "http://127.0.0.1:0"),
		urlOf(openAQStub, "http://127.0.0.1:0"),
		urlOf(nominatimStub, "http://127.0.0.1:0"),
		urlOf(currencyStub, "http://127.0.0.1:0"),
		ns,
		"v1-test",
	)
	return handlers.NewStatusHandler(svc)
}

// statusRouter wires only the status route.
func statusRouter(h *handlers.StatusHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /status/", h.HandleGet)
	return mux
}

// ---- Tests -----------------------------------------------------------------

func TestHandlerStatus_Get_Returns200(t *testing.T) {
	ns := fakes.NewNotificationStore()
	h := newStatusHandler(t, ns, nil, nil, nil, nil, nil)

	srv := httptest.NewServer(statusRouter(h))
	defer srv.Close()

	resp := doJSON(t, srv, http.MethodGet, "/status/", nil)
	defer resp.Body.Close()

	assertStatus(t, resp, http.StatusOK)
	assertContentTypeJSON(t, resp)
}

func TestHandlerStatus_Get_ResponseShape(t *testing.T) {
	ns := fakes.NewNotificationStore()
	h := newStatusHandler(t, ns, nil, nil, nil, nil, nil)

	srv := httptest.NewServer(statusRouter(h))
	defer srv.Close()

	resp := doJSON(t, srv, http.MethodGet, "/status/", nil)
	defer resp.Body.Close()
	assertStatus(t, resp, http.StatusOK)

	var s models.StatusResponse
	mustDecode(t, resp, &s)

	if s.Version != "v1-test" {
		t.Errorf("expected version v1-test, got %q", s.Version)
	}
	if s.Uptime < 0 {
		t.Errorf("uptime should be >= 0, got %d", s.Uptime)
	}
	// All upstream probes go to 127.0.0.1:0 (unreachable), so their codes
	// should be 0, not panics or negative numbers.
	for _, code := range []int{s.CountriesAPI, s.MeteoAPI, s.OpenAQAPI, s.NominatimAPI, s.CurrencyAPI} {
		if code < 0 {
			t.Errorf("API status code should be >= 0, got %d", code)
		}
	}
}

func TestHandlerStatus_Get_UpstreamsAlive(t *testing.T) {
	// When all upstream stubs are alive the status codes should be 200.
	countriesStub := stubs.CountriesServer(http.StatusOK, `[{"name":{"common":"test"}}]`)
	defer countriesStub.Close()
	meteoStub := stubs.MeteoServer(http.StatusOK, `{}`)
	defer meteoStub.Close()
	openAQStub := stubs.OpenAQServer(http.StatusOK, `{}`)
	defer openAQStub.Close()
	nominatimStub := stubs.NominatimServer(http.StatusOK, `[]`)
	defer nominatimStub.Close()
	currencyStub := stubs.CurrencyServer(http.StatusOK, `{}`)
	defer currencyStub.Close()

	ns := fakes.NewNotificationStore()
	h := newStatusHandler(t, ns, countriesStub, meteoStub, openAQStub, nominatimStub, currencyStub)

	srv := httptest.NewServer(statusRouter(h))
	defer srv.Close()

	resp := doJSON(t, srv, http.MethodGet, "/status/", nil)
	defer resp.Body.Close()
	assertStatus(t, resp, http.StatusOK)

	var s models.StatusResponse
	mustDecode(t, resp, &s)

	if s.CountriesAPI != http.StatusOK {
		t.Errorf("expected CountriesAPI 200, got %d", s.CountriesAPI)
	}
	if s.MeteoAPI != http.StatusOK {
		t.Errorf("expected MeteoAPI 200, got %d", s.MeteoAPI)
	}
	if s.OpenAQAPI != http.StatusOK {
		t.Errorf("expected OpenAQAPI 200, got %d", s.OpenAQAPI)
	}
	if s.NominatimAPI != http.StatusOK {
		t.Errorf("expected NominatimAPI 200, got %d", s.NominatimAPI)
	}
	if s.CurrencyAPI != http.StatusOK {
		t.Errorf("expected CurrencyAPI 200, got %d", s.CurrencyAPI)
	}
}

func TestHandlerStatus_Get_NotificationDBReachable(t *testing.T) {
	// When the fake store has 3 notifications, webhooks count should be 3 and
	// NotificationDB should be 200.
	ns := fakes.NewNotificationStore()
	ns.Seed(models.Notification{ID: "n1", URL: "http://a.com", Country: "NO", Event: models.EventRegister})
	ns.Seed(models.Notification{ID: "n2", URL: "http://b.com", Country: "SE", Event: models.EventChange})
	ns.Seed(models.Notification{ID: "n3", URL: "http://c.com", Country: "DK", Event: models.EventDelete})

	h := newStatusHandler(t, ns, nil, nil, nil, nil, nil)
	srv := httptest.NewServer(statusRouter(h))
	defer srv.Close()

	resp := doJSON(t, srv, http.MethodGet, "/status/", nil)
	defer resp.Body.Close()
	assertStatus(t, resp, http.StatusOK)

	var s models.StatusResponse
	mustDecode(t, resp, &s)

	if s.NotificationDB != http.StatusOK {
		t.Errorf("expected NotificationDB 200, got %d", s.NotificationDB)
	}
	if s.Webhooks != 3 {
		t.Errorf("expected Webhooks count 3, got %d", s.Webhooks)
	}
}

func TestHandlerStatus_Get_NotificationDBError(t *testing.T) {
	// Simulate Firestore being unavailable for the notifications collection.
	ns := fakes.NewNotificationStore()
	ns.Err = fakes.ErrInternal

	h := newStatusHandler(t, ns, nil, nil, nil, nil, nil)
	srv := httptest.NewServer(statusRouter(h))
	defer srv.Close()

	resp := doJSON(t, srv, http.MethodGet, "/status/", nil)
	defer resp.Body.Close()

	// The /status/ endpoint always returns 200 — it reports degradation
	// via the NotificationDB field rather than a non-200 HTTP status.
	assertStatus(t, resp, http.StatusOK)

	var s models.StatusResponse
	mustDecode(t, resp, &s)

	if s.NotificationDB == http.StatusOK {
		t.Error("expected NotificationDB to reflect error (should not be 200)")
	}
}

func TestHandlerStatus_Get_UptimeIncreases(t *testing.T) {
	// Two calls made back-to-back: uptime should be >= 0 in both and the
	// service itself should not reset startTime between calls.
	ns := fakes.NewNotificationStore()
	h := newStatusHandler(t, ns, nil, nil, nil, nil, nil)
	srv := httptest.NewServer(statusRouter(h))
	defer srv.Close()

	resp1 := doJSON(t, srv, http.MethodGet, "/status/", nil)
	defer resp1.Body.Close()
	var s1 models.StatusResponse
	mustDecode(t, resp1, &s1)

	resp2 := doJSON(t, srv, http.MethodGet, "/status/", nil)
	defer resp2.Body.Close()
	var s2 models.StatusResponse
	mustDecode(t, resp2, &s2)

	if s2.Uptime < s1.Uptime {
		t.Errorf("uptime should be non-decreasing: first=%d, second=%d", s1.Uptime, s2.Uptime)
	}
}

func TestHandlerStatus_Get_UpstreamDown(t *testing.T) {
	// A stub that immediately returns 503 should be reported as 503 in the
	// status response, not as a server error from our side.
	countriesStub := stubs.CountriesServer(http.StatusServiceUnavailable, `{}`)
	defer countriesStub.Close()

	ns := fakes.NewNotificationStore()
	h := newStatusHandler(t, ns, countriesStub, nil, nil, nil, nil)
	srv := httptest.NewServer(statusRouter(h))
	defer srv.Close()

	resp := doJSON(t, srv, http.MethodGet, "/status/", nil)
	defer resp.Body.Close()
	assertStatus(t, resp, http.StatusOK)

	var s models.StatusResponse
	mustDecode(t, resp, &s)

	if s.CountriesAPI != http.StatusServiceUnavailable {
		t.Errorf("expected CountriesAPI %d, got %d", http.StatusServiceUnavailable, s.CountriesAPI)
	}
}
