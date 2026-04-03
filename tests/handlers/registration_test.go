// Package handlers_test contains table-driven httptest suites for all endpoint
// groups.  Each file is self-contained: it builds the handler under test,
// wires it to an httptest.Server, and then runs a table of cases.
//
// Naming convention:  TestHandler<Resource>_<Method>
package handlers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/handlers"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/service"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/webhooks"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/tests/fakes"
)

// newRegHandler is a test helper that builds a RegistrationHandler backed by a
// fake store and a no-op dispatcher.
func newRegHandler(fs *fakes.RegistrationStore, ns *fakes.NotificationStore) *handlers.RegistrationHandler {
	dispatcher := webhooks.NewDispatcher(ns, nil)
	svc := service.NewRegistrationService(fs, dispatcher)
	return handlers.NewRegistrationHandler(svc)
}

// regRouter wires only the registration routes onto a fresh mux, mirroring the
// production router so path parameters work correctly.
//
// Note: HEAD /registrations/ is not registered separately here because Go
// 1.22's ServeMux rejects it when GET /registrations/{id} is also registered
// (pattern conflict: HEAD is a subset of GET methods but {id} is more
// specific).  The HEAD handler is tested directly via its own subtest below.
func regRouter(h *handlers.RegistrationHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /registrations/", h.HandlePost)
	mux.HandleFunc("GET /registrations/", h.HandleGetAll)
	mux.HandleFunc("GET /registrations/{id}", h.HandleGetOne)
	mux.HandleFunc("PUT /registrations/{id}", h.HandlePut)
	mux.HandleFunc("DELETE /registrations/{id}", h.HandleDelete)
	return mux
}

// seedReg is a convenience fixture.
func seedReg(id, country, iso string) models.Registration {
	return models.Registration{
		ID:      id,
		Country: country,
		ISOCode: iso,
		Features: models.RegistrationFeatures{
			Temperature: true,
		},
		LastChange: "20240101 12:00",
	}
}

// ---- POST /registrations/ --------------------------------------------------

func TestHandlerRegistrations_Post(t *testing.T) {
	validBody := models.RegistrationRequest{
		Country: "Norway",
		ISOCode: "NO",
		Features: models.RegistrationFeatures{
			Temperature: true,
		},
	}

	cases := []struct {
		name       string
		body       any
		wantStatus int
	}{
		{
			name:       "valid request returns 201",
			body:       validBody,
			wantStatus: http.StatusCreated,
		},
		{
			name:       "missing country and isoCode returns 400",
			body:       models.RegistrationRequest{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid isoCode length returns 400",
			body:       models.RegistrationRequest{ISOCode: "NOR"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid isoCode characters returns 400",
			body:       models.RegistrationRequest{ISOCode: "N1"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid currency code returns 400",
			body:       models.RegistrationRequest{ISOCode: "NO", Features: models.RegistrationFeatures{TargetCurrencies: []string{"EURO"}}},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "malformed JSON returns 400",
			body:       `{bad json`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs := fakes.NewRegistrationStore()
			ns := fakes.NewNotificationStore()
			srv := httptest.NewServer(regRouter(newRegHandler(fs, ns)))
			defer srv.Close()

			resp := doJSON(t, srv, http.MethodPost, "/registrations/", tc.body)
			defer resp.Body.Close()

			assertStatus(t, resp, tc.wantStatus)
			if tc.wantStatus == http.StatusCreated {
				assertContentTypeJSON(t, resp)
				var reg models.Registration
				mustDecode(t, resp, &reg)
				if reg.ID == "" {
					t.Error("expected non-empty ID in created registration")
				}
				if reg.LastChange == "" {
					t.Error("expected non-empty LastChange in created registration")
				}
			}
		})
	}
}

// ---- GET /registrations/ ---------------------------------------------------

func TestHandlerRegistrations_GetAll(t *testing.T) {
	cases := []struct {
		name       string
		seed       []models.Registration
		wantStatus int
		wantCount  int
	}{
		{
			name:       "empty store returns empty array",
			seed:       nil,
			wantStatus: http.StatusOK,
			wantCount:  0,
		},
		{
			name:       "two registrations returned",
			seed:       []models.Registration{seedReg("id1", "Norway", "NO"), seedReg("id2", "Sweden", "SE")},
			wantStatus: http.StatusOK,
			wantCount:  2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs := fakes.NewRegistrationStore()
			ns := fakes.NewNotificationStore()
			for _, r := range tc.seed {
				fs.Seed(r)
			}

			srv := httptest.NewServer(regRouter(newRegHandler(fs, ns)))
			defer srv.Close()

			resp := doJSON(t, srv, http.MethodGet, "/registrations/", nil)
			defer resp.Body.Close()

			assertStatus(t, resp, tc.wantStatus)
			assertContentTypeJSON(t, resp)

			var regs []models.Registration
			mustDecode(t, resp, &regs)
			if len(regs) != tc.wantCount {
				t.Errorf("expected %d registrations, got %d", tc.wantCount, len(regs))
			}
		})
	}
}

// ---- HEAD /registrations/ --------------------------------------------------

func TestHandlerRegistrations_Head(t *testing.T) {
	fs := fakes.NewRegistrationStore()
	ns := fakes.NewNotificationStore()
	fs.Seed(seedReg("id1", "Norway", "NO"))

	h := newRegHandler(fs, ns)

	// HEAD needs its own mux without GET /registrations/{id} registered,
	// otherwise Go 1.22 ServeMux raises a pattern conflict.
	headMux := http.NewServeMux()
	headMux.HandleFunc("HEAD /registrations/", h.HandleHead)

	srv := httptest.NewServer(headMux)
	defer srv.Close()

	resp := doJSON(t, srv, http.MethodHead, "/registrations/", nil)
	defer resp.Body.Close()

	assertStatus(t, resp, http.StatusOK)
	if resp.Header.Get("Content-Type") == "" {
		t.Error("HEAD should set Content-Type header")
	}
	if resp.Header.Get("X-Total-Count") != "1" {
		t.Errorf("expected X-Total-Count: 1, got %q", resp.Header.Get("X-Total-Count"))
	}
}

// ---- GET /registrations/{id} -----------------------------------------------

func TestHandlerRegistrations_GetOne(t *testing.T) {
	cases := []struct {
		name       string
		id         string
		seed       *models.Registration
		wantStatus int
	}{
		{
			name:       "existing id returns 200",
			id:         "abc",
			seed:       ptr(seedReg("abc", "Norway", "NO")),
			wantStatus: http.StatusOK,
		},
		{
			name:       "unknown id returns 404",
			id:         "nope",
			seed:       nil,
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs := fakes.NewRegistrationStore()
			ns := fakes.NewNotificationStore()
			if tc.seed != nil {
				fs.Seed(*tc.seed)
			}

			srv := httptest.NewServer(regRouter(newRegHandler(fs, ns)))
			defer srv.Close()

			resp := doJSON(t, srv, http.MethodGet, "/registrations/"+tc.id, nil)
			defer resp.Body.Close()

			assertStatus(t, resp, tc.wantStatus)
		})
	}
}

// ---- PUT /registrations/{id} -----------------------------------------------

func TestHandlerRegistrations_Put(t *testing.T) {
	updateBody := models.RegistrationRequest{
		Country: "Norway",
		ISOCode: "NO",
		Features: models.RegistrationFeatures{
			Precipitation: true,
		},
	}

	cases := []struct {
		name       string
		id         string
		seed       *models.Registration
		body       any
		wantStatus int
	}{
		{
			name:       "valid update returns 200",
			id:         "abc",
			seed:       ptr(seedReg("abc", "Norway", "NO")),
			body:       updateBody,
			wantStatus: http.StatusOK,
		},
		{
			name:       "update non-existent returns 404",
			id:         "ghost",
			seed:       nil,
			body:       updateBody,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "update with invalid body returns 400",
			id:         "abc",
			seed:       ptr(seedReg("abc", "Norway", "NO")),
			body:       models.RegistrationRequest{},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs := fakes.NewRegistrationStore()
			ns := fakes.NewNotificationStore()
			if tc.seed != nil {
				fs.Seed(*tc.seed)
			}

			srv := httptest.NewServer(regRouter(newRegHandler(fs, ns)))
			defer srv.Close()

			resp := doJSON(t, srv, http.MethodPut, "/registrations/"+tc.id, tc.body)
			defer resp.Body.Close()

			assertStatus(t, resp, tc.wantStatus)
		})
	}
}

// ---- DELETE /registrations/{id} --------------------------------------------

func TestHandlerRegistrations_Delete(t *testing.T) {
	cases := []struct {
		name       string
		id         string
		seed       *models.Registration
		wantStatus int
	}{
		{
			name:       "existing id returns 204",
			id:         "abc",
			seed:       ptr(seedReg("abc", "Norway", "NO")),
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "unknown id returns 404",
			id:         "ghost",
			seed:       nil,
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs := fakes.NewRegistrationStore()
			ns := fakes.NewNotificationStore()
			if tc.seed != nil {
				fs.Seed(*tc.seed)
			}

			srv := httptest.NewServer(regRouter(newRegHandler(fs, ns)))
			defer srv.Close()

			resp := doJSON(t, srv, http.MethodDelete, "/registrations/"+tc.id, nil)
			defer resp.Body.Close()

			assertStatus(t, resp, tc.wantStatus)
		})
	}
}

// ---- Store error propagation -----------------------------------------------

func TestHandlerRegistrations_StoreError(t *testing.T) {
	// Simulate Firestore being unavailable.
	fs := fakes.NewRegistrationStore()
	fs.Err = fakes.ErrInternal
	ns := fakes.NewNotificationStore()

	srv := httptest.NewServer(regRouter(newRegHandler(fs, ns)))
	defer srv.Close()

	// GET all should return 500 when the store errors.
	resp := doJSON(t, srv, http.MethodGet, "/registrations/", nil)
	defer resp.Body.Close()
	assertStatus(t, resp, http.StatusInternalServerError)
}

// ---- Response shape --------------------------------------------------------

func TestHandlerRegistrations_PostResponseShape(t *testing.T) {
	fs := fakes.NewRegistrationStore()
	ns := fakes.NewNotificationStore()
	srv := httptest.NewServer(regRouter(newRegHandler(fs, ns)))
	defer srv.Close()

	body := models.RegistrationRequest{
		Country: "Norway",
		ISOCode: "NO",
		Features: models.RegistrationFeatures{
			Temperature:      true,
			TargetCurrencies: []string{"EUR", "USD"},
		},
	}

	resp := doJSON(t, srv, http.MethodPost, "/registrations/", body)
	defer resp.Body.Close()
	assertStatus(t, resp, http.StatusCreated)

	var reg models.Registration
	mustDecode(t, resp, &reg)

	if reg.Country != "Norway" {
		t.Errorf("expected country %q, got %q", "Norway", reg.Country)
	}
	if reg.ISOCode != "NO" {
		t.Errorf("expected isoCode %q, got %q", "NO", reg.ISOCode)
	}
	if !reg.Features.Temperature {
		t.Error("expected temperature feature to be enabled")
	}
	if len(reg.Features.TargetCurrencies) != 2 {
		t.Errorf("expected 2 target currencies, got %d", len(reg.Features.TargetCurrencies))
	}
}

// ---- Shared test helpers ---------------------------------------------------
// These are defined here and reused by the other _test files in the same
// package via the shared package scope.

// doJSON sends a request to srv with the given method and path.
// If body is non-nil it is JSON-encoded and sent as the request body.
// If body is a string it is sent as-is (allows malformed JSON tests).
func doJSON(t *testing.T, srv *httptest.Server, method, path string, body any) *http.Response {
	t.Helper()

	var reqBody *bytes.Buffer
	if body != nil {
		switch v := body.(type) {
		case string:
			reqBody = bytes.NewBufferString(v)
		default:
			b, err := json.Marshal(v)
			if err != nil {
				t.Fatalf("doJSON: marshal: %v", err)
			}
			reqBody = bytes.NewBuffer(b)
		}
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req, err := http.NewRequest(method, srv.URL+path, reqBody)
	if err != nil {
		t.Fatalf("doJSON: new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("doJSON: do request: %v", err)
	}
	return resp
}

// doJSONWithKey is like doJSON but also sets an X-API-Key header.
func doJSONWithKey(t *testing.T, srv *httptest.Server, method, path string, body any, apiKey string) *http.Response {
	t.Helper()
	resp := doJSON(t, srv, method, path, body)
	// We cannot set the header after the request — rebuild:
	resp.Body.Close()

	var reqBody *bytes.Buffer
	if body != nil {
		switch v := body.(type) {
		case string:
			reqBody = bytes.NewBufferString(v)
		default:
			b, err := json.Marshal(v)
			if err != nil {
				t.Fatalf("doJSONWithKey: marshal: %v", err)
			}
			reqBody = bytes.NewBuffer(b)
		}
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req, err := http.NewRequest(method, srv.URL+path, reqBody)
	if err != nil {
		t.Fatalf("doJSONWithKey: new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("X-API-Key", apiKey)

	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("doJSONWithKey: do request: %v", err)
	}
	return r
}

func assertStatus(t *testing.T, resp *http.Response, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Errorf("expected status %d %s, got %d %s",
			want, http.StatusText(want),
			resp.StatusCode, http.StatusText(resp.StatusCode))
	}
}

func assertContentTypeJSON(t *testing.T, resp *http.Response) {
	t.Helper()
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		t.Error("expected Content-Type header, got none")
	}
}

func mustDecode(t *testing.T, resp *http.Response, dst any) {
	t.Helper()
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		t.Fatalf("mustDecode: %v", err)
	}
}

func assertErrorBody(t *testing.T, resp *http.Response, wantFragment string) {
	t.Helper()
	var body struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("assertErrorBody: decode: %v", err)
	}
	if wantFragment != "" && body.Error == "" {
		t.Errorf("expected error message containing %q, got empty string", wantFragment)
	}
}

// ptr returns a pointer to v.
func ptr[T any](v T) *T { return &v }

// fmtURL formats a path with an id segment, e.g. "/registrations/abc".
func fmtURL(base, id string) string { return fmt.Sprintf("%s/%s", base, id) }

// suppress unused import warning
var _ = fmtURL