package handlers

import (
	"net/http"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/service"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/utils"
)

// StatusHandler handles GET /status/.
type StatusHandler struct {
	svc *service.StatusService
}

// NewStatusHandler creates a StatusHandler.
func NewStatusHandler(svc *service.StatusService) *StatusHandler {
	return &StatusHandler{svc: svc}
}

// HandleGet handles GET /status/
func (h *StatusHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	res := h.svc.Get(r.Context())

	resp := models.StatusResponse{
		CountriesAPI:   res.CountriesAPI,
		MeteoAPI:       res.MeteoAPI,
		OpenAQAPI:      res.OpenAQAPI,
		NominatimAPI:   res.NominatimAPI,
		CurrencyAPI:    res.CurrencyAPI,
		NotificationDB: res.NotificationDB,
		Webhooks:       res.Webhooks,
		Version:        res.Version,
		Uptime:         res.Uptime,
	}

	utils.WriteJSON(w, http.StatusOK, resp)
}
