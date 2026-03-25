// Package router wires all HTTP handlers to their routes.
package router

import (
	"net/http"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/handlers"
)

// New builds and returns the application's HTTP mux.
func New(
	reg *handlers.RegistrationHandler,
	dash *handlers.DashboardHandler,
	notif *handlers.NotificationHandler,
	status *handlers.StatusHandler,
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

	// Status
	mux.HandleFunc("GET /status/", status.HandleGet)

	return mux
}
