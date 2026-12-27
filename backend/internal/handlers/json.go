package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
)

// Plain JSON request bodies are capped well above anything the frontend
// sends; the multipart uploads and the settings endpoint cap themselves
// with the larger or smaller limits they need.
const maxJSONBytes = 1 << 20 // 1 MB

// decodeJSON reads one JSON body into v under the global size cap.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBytes)
	return json.NewDecoder(r.Body).Decode(v)
}

// respondDecodeError turns a failed decodeJSON into its status code: an
// over-cap body is 413, everything else is a malformed 400.
func respondDecodeError(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		respondJSON(w, http.StatusRequestEntityTooLarge, ErrorResponse{Error: "request body too large"})
		return
	}
	respondJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
}
