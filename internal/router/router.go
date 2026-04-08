package router

import (
	"net/http"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/handlers"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/store"
)

// New builds and returns the application HTTP mux.
// Auth middleware is disabled for now — re-enable before final submission
// by wrapping the return value with middleware.Auth(authStore, mux).
func New(
	reg *handlers.RegistrationHandler,
	dash *handlers.DashboardHandler,
	notif *handlers.NotificationHandler,
	status *handlers.StatusHandler,
	auth *handlers.AuthHandler,
	authStore store.AuthStore,
) http.Handler {
	_ = authStore // reserved for auth middleware re-enable

	mux := http.NewServeMux()

	// Registrations
	mux.HandleFunc("POST /envdash/v1/registrations/", reg.HandlePost)
	mux.HandleFunc("GET /envdash/v1/registrations/", reg.HandleGetAll)
	mux.HandleFunc("GET /envdash/v1/registrations/{id}", reg.HandleGetOne)
	mux.HandleFunc("PUT /envdash/v1/registrations/{id}", reg.HandlePut)
	mux.HandleFunc("DELETE /envdash/v1/registrations/{id}", reg.HandleDelete)

	// Dashboards
	mux.HandleFunc("GET /envdash/v1/dashboards/{id}", dash.HandleGetOne)

	// Notifications
	mux.HandleFunc("POST /envdash/v1/notifications/", notif.HandlePost)
	mux.HandleFunc("GET /envdash/v1/notifications/", notif.HandleGetAll)
	mux.HandleFunc("GET /envdash/v1/notifications/{id}", notif.HandleGetOne)
	mux.HandleFunc("DELETE /envdash/v1/notifications/{id}", notif.HandleDelete)

	// Status (public)
	mux.HandleFunc("GET /envdash/v1/status/", status.HandleGet)

	// Auth
	mux.HandleFunc("POST /envdash/v1/auth/", auth.HandlePost)
	mux.HandleFunc("DELETE /envdash/v1/auth/{key}", auth.HandleDelete)

	return mux
}
