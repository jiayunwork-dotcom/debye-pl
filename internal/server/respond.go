package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
)

const maxBodyBytes = 4 << 20

type APIError struct {
	Message string `json:"error"`
}

func (e *APIError) Error() string {
	return e.Message
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("server: encode response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, err error) {
	msg := err.Error()
	var ae *APIError
	if errors.As(err, &ae) {
		msg = ae.Message
	}
	writeJSON(w, status, map[string]string{"error": msg})
}

func httpError(format string, args ...any) *APIError {
	return &APIError{Message: fmt.Sprintf(format, args...)}
}
