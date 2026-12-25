package httpserver

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

const maxBodyBytes = 16 << 10

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// writeError sends a stable code; the frontend maps it to Russian text.
func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

// readJSON decodes the body into dst and answers the request itself on failure.
// Requiring application/json also stops HTML forms on other sites from posting here.
func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "json_required")
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	err = dec.Decode(dst)
	if err == nil {
		// The body must hold exactly one JSON value: reading on to EOF rejects
		// trailing data and also applies the size limit to the whole body.
		if err = dec.Decode(&struct{}{}); errors.Is(err, io.EOF) {
			return true
		}
	}
	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
		writeError(w, http.StatusRequestEntityTooLarge, "body_too_large")
		return false
	}
	writeError(w, http.StatusBadRequest, "invalid_json")
	return false
}
