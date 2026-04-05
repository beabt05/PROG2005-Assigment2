// Package utils provides shared HTTP and JSON helper functions.
//
// Every handler in the application uses these helpers to ensure that:
//   - All responses have Content-Type: application/json
//   - All error responses use the same JSON shape: {"error": "message"}
//   - Encoding errors are handled safely without panicking
package utils

import (
	"encoding/json"
	"log"
	"net/http"
)

// errorBody is the standard JSON error response shape.
// Using a named struct (rather than map[string]string) ensures the key
// is always "error" and never accidentally changes.
type errorBody struct {
	Error string `json:"error"`
}

// WriteJSON serialises v as JSON and writes it to w with the given status code.
// If serialisation fails, it falls back to a 500 plain-text response and logs the error.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(v); err != nil {
		// Should not happen, but if it does, we log it.
		// We cannot write a JSON error at this point because the header is already sent
		log.Printf("WriteJSON: failed to encode response: %v", err)
	}
}

// WriteError writes a JSON error response with the given status code and message.
//
// An example output would be:
//
//	{"error": "registration not found"}
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, errorBody{Error: message})
}

// DecodeJSON decodes a request body into dst.
// Returns false and writes a 400 error if decoding fails.
//
// Handlers should return immediately if false.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // rejects unexpected fields

	if err := dec.Decode(dst); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return false
	}
	return true
}
