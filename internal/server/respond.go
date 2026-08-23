package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
)

// maxBodyBytes caps request bodies at 4 MiB, far more than any scan
// request needs while still protecting the process.
const maxBodyBytes = 4 << 20

// APIError is the JSON error shape returned by every failing route.
// The API always answers with an error body (never an empty 200).
type APIError struct {
	Message string `json:"error"`
}

func (e *APIError) Error() string {
	return e.Message
}

// writeJSON encodes v with the application/json content type.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("server: encode response: %v", err)
	}
}

// writeError answers with an {"error": msg} body. If the error is an
// *APIError its message is used verbatim; otherwise the error string
// is passed through so validation wording stays consistent.
func writeError(w http.ResponseWriter, status int, err error) {
	msg := err.Error()
	var ae *APIError
	if errors.As(err, &ae) {
		msg = ae.Message
	}
	writeJSON(w, status, map[string]string{"error": msg})
}

// httpError builds an *APIError with a formatted message.
func httpError(format string, args ...any) *APIError {
	return &APIError{Message: fmt.Sprintf(format, args...)}
}
