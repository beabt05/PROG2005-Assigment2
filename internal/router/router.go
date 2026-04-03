// Package router wires all HTTP handlers to their routes.
//
// Change from the skeleton: the auth middleware now wraps the entire mux so
// that all routes except GET /status/ and POST /auth/ require a valid
// X-API-Key header.  The auth handler routes are also wired here.
package router

import (
	"net/http"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/handlers"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/middleware"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/store"
)

// New builds and returns the application's HTTP mux wrapped with auth middleware.
func New(
	reg *handlers.RegistrationHandler,
	dash *handlers.DashboardHandler,
	notif *handlers.NotificationHandler,
	status *handlers.StatusHandler,
	auth *handlers.AuthHandler,
	authStore store.AuthStore,
) http.Handler {
	mux := http.NewServeMux()

	// Registrations
	mux.HandleFunc("POST /registrations/", reg.HandlePost)
	mux.HandleFunc("GET /registrations/", reg.HandleGetAll)
	mux.HandleFunc("HEAD /registrations/", reg.HandleHead)
	mux.HandleFunc("GET /registrations/{id}", reg.HandleGetOne)
	mux.HandleFunc("PUT /registrations/{id}", reg.HandlePut)
	mux.HandleFunc("DELETE /registrations/{id}", reg.HandleDelete)

	// Dashboards
	mux.HandleFunc("GET /dashboards/{id}", dash.HandleGetOne)

	// Notifications
	mux.HandleFunc("POST /notifications/", notif.HandlePost)
	mux.HandleFunc("GET /notifications/", notif.HandleGetAll)
	mux.HandleFunc("GET /notifications/{id}", notif.HandleGetOne)
	mux.HandleFunc("DELETE /notifications/{id}", notif.HandleDelete)

	// Status — public, but still registered through the mux so the middleware
	// can identify it and allow it through.
	mux.HandleFunc("GET /status/", status.HandleGet)

	// Auth — POST is public (no key yet), DELETE requires a valid key.
	mux.HandleFunc("POST /auth/", auth.HandlePost)
	mux.HandleFunc("DELETE /auth/{key}", auth.HandleDelete)

	// Wrap the entire mux with the auth middleware.
	return middleware.Auth(authStore, mux)
}