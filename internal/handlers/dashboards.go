package handlers

import (
	"net/http"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/service"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/utils"
)

// DashboardHandler handles HTTP requests for /dashboards/.
type DashboardHandler struct {
	svc *service.DashboardService
}

// NewDashboardHandler creates a DashboardHandler.
func NewDashboardHandler(svc *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{svc: svc}
}

// HandleGetOne handles GET /dashboards/{id}
func (h *DashboardHandler) HandleGetOne(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	dash, err := h.svc.Get(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	utils.WriteJSON(w, http.StatusOK, dash)
}
