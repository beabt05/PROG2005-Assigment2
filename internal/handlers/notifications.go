package handlers

import (
	"net/http"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/service"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/utils"
)

// NotificationHandler handles HTTP requests for /notifications/.
type NotificationHandler struct {
	svc *service.NotificationService
}

// NewNotificationHandler creates a NotificationHandler.
func NewNotificationHandler(svc *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{svc: svc}
}

// HandlePost handles POST /notifications/
func (h *NotificationHandler) HandlePost(w http.ResponseWriter, r *http.Request) {
	var req models.NotificationRequest
	if !utils.DecodeJSON(w, r, &req) {
		return
	}

	n, err := h.svc.Create(r.Context(), req)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	utils.WriteJSON(w, http.StatusCreated, n)
}

// HandleGetOne handles GET /notifications/{id}
func (h *NotificationHandler) HandleGetOne(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	n, err := h.svc.Get(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	utils.WriteJSON(w, http.StatusOK, n)
}

// HandleGetAll handles GET /notifications/
func (h *NotificationHandler) HandleGetAll(w http.ResponseWriter, r *http.Request) {
	ns, err := h.svc.GetAll(r.Context())
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to list notifications")
		return
	}

	utils.WriteJSON(w, http.StatusOK, ns)
}

// HandleDelete handles DELETE /notifications/{id}
func (h *NotificationHandler) HandleDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.svc.Delete(r.Context(), id); err != nil {
		handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
