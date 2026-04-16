package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/store"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/utils"
)

// AuthHandler handles HTTP requests for /auth/.
type AuthHandler struct {
	store store.AuthStore
}

// NewAuthHandler creates an AuthHandler.
func NewAuthHandler(s store.AuthStore) *AuthHandler {
	return &AuthHandler{store: s}
}

// HandlePost handles POST /auth/
// Accepts a name + email, generates a new API key, persists it, and returns
// the key to the caller.  This endpoint is intentionally public and no key
// is required to obtain one.
func (h *AuthHandler) HandlePost(w http.ResponseWriter, r *http.Request) {
	var req models.AuthRequest
	if !utils.DecodeJSON(w, r, &req) {
		return
	}

	if req.Name == "" {
		utils.WriteError(w, http.StatusBadRequest, "'name' is required")
		return
	}
	if req.Email == "" {
		utils.WriteError(w, http.StatusBadRequest, "'email' is required")
		return
	}

	rawKey, err := generateKey()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "could not generate API key")
		return
	}

	now := time.Now().Format(models.TimestampFormat)

	ak := models.AuthKey{
		Key:       rawKey,
		Name:      req.Name,
		Email:     req.Email,
		CreatedAt: now,
		Revoked:   false, //explicit, Firestore does guarantee zero values on read
	}

	if err := h.store.Save(r.Context(), ak); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "could not persist API key")
		return
	}

	utils.WriteJSON(w, http.StatusCreated, models.AuthResponse{
		Key:       rawKey,
		CreatedAt: now,
	})
}

// HandleDelete handles DELETE /auth/{key}
// Revokes the given API key. Requires a valid (non-revoked) API key itself
// via the X-API-Key header which is enforced by the auth middleware.
// Revoking marks the key as inactive without deleting it, preserving an audit trail.
func (h *AuthHandler) HandleDelete(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if key == "" {
		utils.WriteError(w, http.StatusBadRequest, "key path parameter is required")
		return
	}

	if err := h.store.Revoke(r.Context(), key); err != nil {
		if err == store.ErrNotFound {
			utils.WriteError(w, http.StatusNotFound, "API key not found")
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, "could not revoke API key")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// generateKey returns a cryptographically random 32-byte hex string.
// This produces a 64-character key suitable as a bearer token.
func generateKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
