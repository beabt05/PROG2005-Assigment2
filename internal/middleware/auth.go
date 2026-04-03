// Package middleware contains HTTP middleware for the application.
//
// Auth middleware reads the X-API-Key header on every incoming request and
// checks it against the AuthStore.
//
// Public routes (no key required):
//   - GET  /status/
//   - POST /auth/
//
// Missing key  → 401 Unauthorized
// Unknown key  → 401 Unauthorized   (do not reveal whether a key ever existed)
// Revoked key  → 403 Forbidden
// Valid key    → request proceeds
package middleware

import (
	"net/http"
	"strings"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/store"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/utils"
)

const apiKeyHeader = "X-API-Key"

// Auth returns a middleware that enforces API key authentication on all routes
// except the explicitly public ones.
//
// The authStore is called on every protected request; it should be fast
// (Firestore Get by document ID is a single RPC).
func Auth(authStore store.AuthStore, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isPublicRoute(r) {
			next.ServeHTTP(w, r)
			return
		}

		key := strings.TrimSpace(r.Header.Get(apiKeyHeader))
		if key == "" {
			utils.WriteError(w, http.StatusUnauthorized, "missing API key: set the X-API-Key header")
			return
		}

		ak, err := authStore.GetByKey(r.Context(), key)
		if err != nil {
			// Treat both ErrNotFound and any store error as 401 so that we
			// do not reveal whether a key ever existed.
			utils.WriteError(w, http.StatusUnauthorized, "invalid API key")
			return
		}

		if ak.Revoked {
			utils.WriteError(w, http.StatusForbidden, "API key has been revoked")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// isPublicRoute returns true for routes that do not require authentication.
//
// Rules:
//   - GET  /status/  is always public.
//   - POST /auth/    is always public (used to obtain a key in the first place).
func isPublicRoute(r *http.Request) bool {
	path := r.URL.Path
	method := r.Method

	// Normalise trailing slash for comparison.
	normPath := strings.TrimRight(path, "/")

	switch {
	case normPath == "/status" && method == http.MethodGet:
		return true
	case normPath == "/auth" && method == http.MethodPost:
		return true
	default:
		return false
	}
}