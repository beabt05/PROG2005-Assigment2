package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/handlers"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/middleware"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/tests/fakes"
)

// authRouter wires the auth routes and wraps everything with the auth
// middleware — exactly as the production router does.
func authRouter(authStore *fakes.AuthStore) http.Handler {
	authHandler := handlers.NewAuthHandler(authStore)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/", authHandler.HandlePost)
	mux.HandleFunc("DELETE /auth/{key}", authHandler.HandleDelete)
	// A protected sentinel route so we can test the middleware directly.
	mux.HandleFunc("GET /registrations/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /status/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	return middleware.Auth(authStore, mux)
}

// ---- POST /auth/ -----------------------------------------------------------

func TestHandlerAuth_Post(t *testing.T) {
	cases := []struct {
		name       string
		body       any
		wantStatus int
	}{
		{
			name:       "valid request creates key and returns 201",
			body:       models.AuthRequest{Name: "Alice", Email: "alice@example.com"},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "missing name returns 400",
			body:       models.AuthRequest{Email: "alice@example.com"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing email returns 400",
			body:       models.AuthRequest{Name: "Alice"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "malformed JSON returns 400",
			body:       `{bad`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			as := fakes.NewAuthStore()
			srv := httptest.NewServer(authRouter(as))
			defer srv.Close()

			resp := doJSON(t, srv, http.MethodPost, "/auth/", tc.body)
			defer resp.Body.Close()

			assertStatus(t, resp, tc.wantStatus)
			if tc.wantStatus == http.StatusCreated {
				assertContentTypeJSON(t, resp)
				var ar models.AuthResponse
				mustDecode(t, resp, &ar)
				if ar.Key == "" {
					t.Error("expected non-empty API key in response")
				}
				if ar.CreatedAt == "" {
					t.Error("expected non-empty CreatedAt in response")
				}
			}
		})
	}
}

// ---- POST /auth/ response shape --------------------------------------------

func TestHandlerAuth_Post_ResponseShape(t *testing.T) {
	as := fakes.NewAuthStore()
	srv := httptest.NewServer(authRouter(as))
	defer srv.Close()

	body := models.AuthRequest{Name: "Bob", Email: "bob@example.com"}
	resp := doJSON(t, srv, http.MethodPost, "/auth/", body)
	defer resp.Body.Close()
	assertStatus(t, resp, http.StatusCreated)

	var ar models.AuthResponse
	mustDecode(t, resp, &ar)

	// Key should be a 64-character hex string (32 bytes).
	if len(ar.Key) != 64 {
		t.Errorf("expected 64-char key, got %d chars: %q", len(ar.Key), ar.Key)
	}
}

// ---- DELETE /auth/{key} ----------------------------------------------------

func TestHandlerAuth_Delete(t *testing.T) {
	cases := []struct {
		name       string
		seedKey    string
		deleteKey  string
		wantStatus int
	}{
		{
			name:       "revoke existing key returns 204",
			seedKey:    "validkey1234",
			deleteKey:  "validkey1234",
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "revoke unknown key returns 404",
			seedKey:    "",
			deleteKey:  "nosuchkey",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			as := fakes.NewAuthStore()
			// Seed a valid active key so the middleware lets DELETE through.
			callerKey := "caller-key-abc"
			as.Seed(models.AuthKey{Key: callerKey, Name: "Caller", Email: "c@c.com", Revoked: false})

			if tc.seedKey != "" {
				as.Seed(models.AuthKey{Key: tc.seedKey, Name: "Target", Email: "t@t.com", Revoked: false})
			}

			srv := httptest.NewServer(authRouter(as))
			defer srv.Close()

			resp := doJSONWithKey(t, srv, http.MethodDelete, "/auth/"+tc.deleteKey, nil, callerKey)
			defer resp.Body.Close()

			assertStatus(t, resp, tc.wantStatus)
		})
	}
}

// ---- Middleware behaviour --------------------------------------------------

func TestMiddlewareAuth_MissingKey(t *testing.T) {
	as := fakes.NewAuthStore()
	srv := httptest.NewServer(authRouter(as))
	defer srv.Close()

	// No X-API-Key header on a protected route.
	resp := doJSON(t, srv, http.MethodGet, "/registrations/", nil)
	defer resp.Body.Close()

	assertStatus(t, resp, http.StatusUnauthorized)
	assertContentTypeJSON(t, resp)
	assertErrorBody(t, resp, "")
}

func TestMiddlewareAuth_InvalidKey(t *testing.T) {
	as := fakes.NewAuthStore()
	srv := httptest.NewServer(authRouter(as))
	defer srv.Close()

	resp := doJSONWithKey(t, srv, http.MethodGet, "/registrations/", nil, "totally-made-up-key")
	defer resp.Body.Close()

	assertStatus(t, resp, http.StatusUnauthorized)
}

func TestMiddlewareAuth_RevokedKey(t *testing.T) {
	as := fakes.NewAuthStore()
	as.Seed(models.AuthKey{Key: "revoked-key", Name: "Old", Email: "old@x.com", Revoked: true})

	srv := httptest.NewServer(authRouter(as))
	defer srv.Close()

	resp := doJSONWithKey(t, srv, http.MethodGet, "/registrations/", nil, "revoked-key")
	defer resp.Body.Close()

	assertStatus(t, resp, http.StatusForbidden)
}

func TestMiddlewareAuth_ValidKey(t *testing.T) {
	as := fakes.NewAuthStore()
	as.Seed(models.AuthKey{Key: "good-key", Name: "Alice", Email: "a@x.com", Revoked: false})

	srv := httptest.NewServer(authRouter(as))
	defer srv.Close()

	resp := doJSONWithKey(t, srv, http.MethodGet, "/registrations/", nil, "good-key")
	defer resp.Body.Close()

	assertStatus(t, resp, http.StatusOK)
}

func TestMiddlewareAuth_StatusIsPublic(t *testing.T) {
	// GET /status/ must work without any key.
	as := fakes.NewAuthStore()
	srv := httptest.NewServer(authRouter(as))
	defer srv.Close()

	resp := doJSON(t, srv, http.MethodGet, "/status/", nil)
	defer resp.Body.Close()

	assertStatus(t, resp, http.StatusOK)
}

func TestMiddlewareAuth_PostAuthIsPublic(t *testing.T) {
	// POST /auth/ must work without any key.
	as := fakes.NewAuthStore()
	srv := httptest.NewServer(authRouter(as))
	defer srv.Close()

	body := models.AuthRequest{Name: "New", Email: "new@x.com"}
	resp := doJSON(t, srv, http.MethodPost, "/auth/", body)
	defer resp.Body.Close()

	assertStatus(t, resp, http.StatusCreated)
}

func TestMiddlewareAuth_StoreError_Returns401(t *testing.T) {
	// If the auth store itself errors, we should get 401 (not 500), so we
	// don't leak implementation details.
	as := fakes.NewAuthStore()
	as.Err = fakes.ErrInternal

	srv := httptest.NewServer(authRouter(as))
	defer srv.Close()

	resp := doJSONWithKey(t, srv, http.MethodGet, "/registrations/", nil, "any-key")
	defer resp.Body.Close()

	assertStatus(t, resp, http.StatusUnauthorized)
}