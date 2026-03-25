// Package handlers contains all HTTP handler functions.
//
//   - Handlers are intentionally thin: they only handle HTTP concerns
//     (parsing requests, writing responses, extracting path parameters).
//   - All business logic lives in the service layer.
package handlers

import (
	"errors"
	"net/http"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/service"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/utils"
)

// RegistrationHandler handles HTTP requests for /registrations/.
type RegistrationHandler struct {
	svc *service.RegistrationService
}

// NewRegistrationHandler creates a RegistrationHandler.
func NewRegistrationHandler(svc *service.RegistrationService) *RegistrationHandler {
	return &RegistrationHandler{svc: svc}
}

// HandlePost handles POST /registrations/
// Creates a new registration and returns 201 on success.
func (h *RegistrationHandler) HandlePost(w http.ResponseWriter, r *http.Request) {
	var req models.RegistrationRequest
	if !utils.DecodeJSON(w, r, &req) {
		return
	}

	reg, err := h.svc.Create(r.Context(), req)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	utils.WriteJSON(w, http.StatusCreated, reg)
}

// HandleGetOne handles GET /registrations/{id}
func (h *RegistrationHandler) HandleGetOne(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	reg, err := h.svc.Get(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	utils.WriteJSON(w, http.StatusOK, reg)
}

// HandleGetAll handles GET /registrations/
func (h *RegistrationHandler) HandleGetAll(w http.ResponseWriter, r *http.Request) {
	regs, err := h.svc.GetAll(r.Context())
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to list registrations")
		return
	}

	utils.WriteJSON(w, http.StatusOK, regs)
}

// HandlePut handles PUT /registrations/{id}
// Replaces the full registration document.
func (h *RegistrationHandler) HandlePut(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req models.RegistrationRequest
	if !utils.DecodeJSON(w, r, &req) {
		return
	}

	reg, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	utils.WriteJSON(w, http.StatusOK, reg)
}

// HandleDelete handles DELETE /registrations/{id}
func (h *RegistrationHandler) HandleDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.svc.Delete(r.Context(), id); err != nil {
		handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// HandleHead handles HEAD /registrations/
// Returns the same headers as GET /registrations/ but no body.
func (h *RegistrationHandler) HandleHead(w http.ResponseWriter, r *http.Request) {
	regs, err := h.svc.GetAll(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// Set Content-Type as it would appear in the GET response.
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Total-Count", itoa(len(regs)))
	w.WriteHeader(http.StatusOK)
	// HEAD must not write a body.
}

// - - - Shared error handler - - -

// handleServiceError maps service-layer errors to HTTP responses.
// This is the single place where service errors become HTTP status codes.
func handleServiceError(w http.ResponseWriter, err error) {
	var notFound *service.NotFoundError
	if errors.As(err, &notFound) {
		utils.WriteError(w, http.StatusNotFound, err.Error())
		return
	}

	var validation *service.ValidationError
	if errors.As(err, &validation) {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Unexpected server error.
	utils.WriteError(w, http.StatusInternalServerError, "internal server error")
}

// itoa converts an int to string without importing strconv in every handler.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	buf := make([]byte, 0, 10)
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	return string(buf)
}
