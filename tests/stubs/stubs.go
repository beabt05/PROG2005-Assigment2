// Package stubs provides httptest.Server helpers that stand in for the five
// upstream APIs used by the dashboard service.
//
// Each constructor accepts the JSON body you want it to return and the HTTP
// status code it should respond with. Pass the server's URL into config.Config
// so the real clients hit the stub instead of the network.
//
// Call server.Close() (or defer it) in every test that creates one.
package stubs

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
)

// CountriesServer returns a stub for the REST Countries API.
// It always responds to any GET request with the supplied body / status.
func CountriesServer(status int, body any) *httptest.Server {
	return jsonServer(status, body)
}

// MeteoServer returns a stub for the Open-Meteo API.
func MeteoServer(status int, body any) *httptest.Server {
	return jsonServer(status, body)
}

// OpenAQServer returns a stub for the OpenAQ v3 API.
func OpenAQServer(status int, body any) *httptest.Server {
	return jsonServer(status, body)
}

// NominatimServer returns a stub for the Nominatim / OSM API.
func NominatimServer(status int, body any) *httptest.Server {
	return jsonServer(status, body)
}

// CurrencyServer returns a stub for the Currency API.
func CurrencyServer(status int, body any) *httptest.Server {
	return jsonServer(status, body)
}

// WebhookCatcher starts a test server that records every POST body it receives.
// Use Payloads() to inspect what was sent after the fact.
// This is useful for verifying that lifecycle / threshold webhooks fire
// correctly without hitting a real endpoint.
func WebhookCatcher() *WebhookCatcherServer {
	s := &WebhookCatcherServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err == nil {
			s.payloads = append(s.payloads, payload)
		}
		w.WriteHeader(http.StatusOK)
	}))
	return s
}

// WebhookCatcherServer wraps an httptest.Server that captures POST payloads.
type WebhookCatcherServer struct {
	*httptest.Server
	payloads []map[string]any
}

// Payloads returns a copy of all captured payloads in arrival order.
func (w *WebhookCatcherServer) Payloads() []map[string]any {
	out := make([]map[string]any, len(w.payloads))
	copy(out, w.payloads)
	return out
}

// jsonServer is the shared implementation: it serialises body as JSON and
// returns status on every request.  If body is already a []byte it is written
// as-is so callers can supply pre-serialised fixtures.
func jsonServer(status int, body any) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		switch v := body.(type) {
		case []byte:
			_, _ = w.Write(v)
		case string:
			_, _ = w.Write([]byte(v))
		default:
			_ = json.NewEncoder(w).Encode(v)
		}
	}))
}