package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/handlers"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/service"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/tests/fakes"
)

// newNotifHandler builds a NotificationHandler backed by a fake store.
func newNotifHandler(ns *fakes.NotificationStore) *handlers.NotificationHandler {
	svc := service.NewNotificationService(ns)
	return handlers.NewNotificationHandler(svc)
}

// notifRouter wires only the notification routes.
func notifRouter(h *handlers.NotificationHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /notifications/", h.HandlePost)
	mux.HandleFunc("GET /notifications/", h.HandleGetAll)
	mux.HandleFunc("GET /notifications/{id}", h.HandleGetOne)
	mux.HandleFunc("DELETE /notifications/{id}", h.HandleDelete)
	return mux
}

// seedNotif is a convenience fixture.
func seedNotif(id, url, country string, event models.EventType) models.Notification {
	return models.Notification{
		ID:      id,
		URL:     url,
		Country: country,
		Event:   event,
	}
}

// seedThresholdNotif returns a notification with a threshold config attached.
func seedThresholdNotif(id string) models.Notification {
	return models.Notification{
		ID:      id,
		URL:     "http://example.com/hook",
		Country: "NO",
		Event:   models.EventThreshold,
		Threshold: &models.ThresholdConfig{
			Field:    "temperature",
			Operator: ">",
			Value:    30,
		},
	}
}

// ---- POST /notifications/ --------------------------------------------------

func TestHandlerNotifications_Post(t *testing.T) {
	validReq := models.NotificationRequest{
		URL:     "http://example.com/hook",
		Country: "NO",
		Event:   models.EventRegister,
	}

	cases := []struct {
		name       string
		body       any
		wantStatus int
	}{
		{
			name:       "valid REGISTER webhook returns 201",
			body:       validReq,
			wantStatus: http.StatusCreated,
		},
		{
			name: "valid THRESHOLD webhook returns 201",
			body: models.NotificationRequest{
				URL:     "http://example.com/hook",
				Country: "NO",
				Event:   models.EventThreshold,
				Threshold: &models.ThresholdConfig{
					Field:    "pm25",
					Operator: ">",
					Value:    50,
				},
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "missing url returns 400",
			body:       models.NotificationRequest{Country: "NO", Event: models.EventRegister},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "url without scheme returns 400",
			body:       models.NotificationRequest{URL: "example.com/hook", Country: "NO", Event: models.EventRegister},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing country returns 400",
			body:       models.NotificationRequest{URL: "http://example.com/hook", Event: models.EventRegister},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid event type returns 400",
			body:       models.NotificationRequest{URL: "http://example.com/hook", Country: "NO", Event: "BOGUS"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "THRESHOLD without threshold config returns 400",
			body: models.NotificationRequest{
				URL:     "http://example.com/hook",
				Country: "NO",
				Event:   models.EventThreshold,
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "non-THRESHOLD with threshold config returns 400",
			body: models.NotificationRequest{
				URL:     "http://example.com/hook",
				Country: "NO",
				Event:   models.EventRegister,
				Threshold: &models.ThresholdConfig{
					Field:    "temperature",
					Operator: ">",
					Value:    30,
				},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "invalid threshold field returns 400",
			body: models.NotificationRequest{
				URL:     "http://example.com/hook",
				Country: "NO",
				Event:   models.EventThreshold,
				Threshold: &models.ThresholdConfig{
					Field:    "humidity",
					Operator: ">",
					Value:    50,
				},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "invalid threshold operator returns 400",
			body: models.NotificationRequest{
				URL:     "http://example.com/hook",
				Country: "NO",
				Event:   models.EventThreshold,
				Threshold: &models.ThresholdConfig{
					Field:    "pm25",
					Operator: "!=",
					Value:    50,
				},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "malformed JSON returns 400",
			body:       `{broken`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ns := fakes.NewNotificationStore()
			srv := httptest.NewServer(notifRouter(newNotifHandler(ns)))
			defer srv.Close()

			resp := doJSON(t, srv, http.MethodPost, "/notifications/", tc.body)
			defer resp.Body.Close()

			assertStatus(t, resp, tc.wantStatus)
			if tc.wantStatus == http.StatusCreated {
				assertContentTypeJSON(t, resp)
				var n models.Notification
				mustDecode(t, resp, &n)
				if n.ID == "" {
					t.Error("expected non-empty ID in created notification")
				}
			}
		})
	}
}

// ---- GET /notifications/ ---------------------------------------------------

func TestHandlerNotifications_GetAll(t *testing.T) {
	cases := []struct {
		name       string
		seed       []models.Notification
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
			name: "multiple notifications returned",
			seed: []models.Notification{
				seedNotif("n1", "http://a.com/hook", "NO", models.EventRegister),
				seedNotif("n2", "http://b.com/hook", "SE", models.EventDelete),
			},
			wantStatus: http.StatusOK,
			wantCount:  2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ns := fakes.NewNotificationStore()
			for _, n := range tc.seed {
				ns.Seed(n)
			}

			srv := httptest.NewServer(notifRouter(newNotifHandler(ns)))
			defer srv.Close()

			resp := doJSON(t, srv, http.MethodGet, "/notifications/", nil)
			defer resp.Body.Close()

			assertStatus(t, resp, tc.wantStatus)
			assertContentTypeJSON(t, resp)

			var ns2 []models.Notification
			mustDecode(t, resp, &ns2)
			if len(ns2) != tc.wantCount {
				t.Errorf("expected %d notifications, got %d", tc.wantCount, len(ns2))
			}
		})
	}
}

// ---- GET /notifications/{id} -----------------------------------------------

func TestHandlerNotifications_GetOne(t *testing.T) {
	cases := []struct {
		name       string
		id         string
		seed       *models.Notification
		wantStatus int
	}{
		{
			name:       "existing id returns 200",
			id:         "n1",
			seed:       ptr(seedNotif("n1", "http://a.com/hook", "NO", models.EventRegister)),
			wantStatus: http.StatusOK,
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
			ns := fakes.NewNotificationStore()
			if tc.seed != nil {
				ns.Seed(*tc.seed)
			}

			srv := httptest.NewServer(notifRouter(newNotifHandler(ns)))
			defer srv.Close()

			resp := doJSON(t, srv, http.MethodGet, "/notifications/"+tc.id, nil)
			defer resp.Body.Close()

			assertStatus(t, resp, tc.wantStatus)
		})
	}
}

// ---- DELETE /notifications/{id} --------------------------------------------

func TestHandlerNotifications_Delete(t *testing.T) {
	cases := []struct {
		name       string
		id         string
		seed       *models.Notification
		wantStatus int
	}{
		{
			name:       "existing id returns 204",
			id:         "n1",
			seed:       ptr(seedNotif("n1", "http://a.com/hook", "NO", models.EventRegister)),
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
			ns := fakes.NewNotificationStore()
			if tc.seed != nil {
				ns.Seed(*tc.seed)
			}

			srv := httptest.NewServer(notifRouter(newNotifHandler(ns)))
			defer srv.Close()

			resp := doJSON(t, srv, http.MethodDelete, "/notifications/"+tc.id, nil)
			defer resp.Body.Close()

			assertStatus(t, resp, tc.wantStatus)
		})
	}
}

// ---- Store error propagation -----------------------------------------------

func TestHandlerNotifications_StoreError(t *testing.T) {
	ns := fakes.NewNotificationStore()
	ns.Err = fakes.ErrInternal

	srv := httptest.NewServer(notifRouter(newNotifHandler(ns)))
	defer srv.Close()

	resp := doJSON(t, srv, http.MethodGet, "/notifications/", nil)
	defer resp.Body.Close()
	assertStatus(t, resp, http.StatusInternalServerError)
}

// ---- Response shape --------------------------------------------------------

func TestHandlerNotifications_PostResponseShape(t *testing.T) {
	ns := fakes.NewNotificationStore()
	srv := httptest.NewServer(notifRouter(newNotifHandler(ns)))
	defer srv.Close()

	body := models.NotificationRequest{
		URL:     "https://example.com/hook",
		Country: "no", // should be uppercased by service
		Event:   models.EventChange,
	}

	resp := doJSON(t, srv, http.MethodPost, "/notifications/", body)
	defer resp.Body.Close()
	assertStatus(t, resp, http.StatusCreated)

	var n models.Notification
	mustDecode(t, resp, &n)

	if n.Country != "NO" {
		t.Errorf("expected country to be uppercased to NO, got %q", n.Country)
	}
	if n.Event != models.EventChange {
		t.Errorf("expected event %q, got %q", models.EventChange, n.Event)
	}
	if n.URL != body.URL {
		t.Errorf("expected url %q, got %q", body.URL, n.URL)
	}
}

// ---- Threshold notification response shape ---------------------------------

func TestHandlerNotifications_ThresholdShape(t *testing.T) {
	ns := fakes.NewNotificationStore()
	srv := httptest.NewServer(notifRouter(newNotifHandler(ns)))
	defer srv.Close()

	body := models.NotificationRequest{
		URL:     "https://example.com/hook",
		Country: "NO",
		Event:   models.EventThreshold,
		Threshold: &models.ThresholdConfig{
			Field:    "pm10",
			Operator: ">=",
			Value:    100,
		},
	}

	resp := doJSON(t, srv, http.MethodPost, "/notifications/", body)
	defer resp.Body.Close()
	assertStatus(t, resp, http.StatusCreated)

	var n models.Notification
	mustDecode(t, resp, &n)

	if n.Threshold == nil {
		t.Fatal("expected threshold to be present in response")
	}
	if n.Threshold.Field != "pm10" {
		t.Errorf("expected threshold field pm10, got %q", n.Threshold.Field)
	}
	if n.Threshold.Operator != ">=" {
		t.Errorf("expected threshold operator >=, got %q", n.Threshold.Operator)
	}
	if n.Threshold.Value != 100 {
		t.Errorf("expected threshold value 100, got %v", n.Threshold.Value)
	}
}