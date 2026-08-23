package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"debye-pl/internal/plasma"
)

// handleDebye serves POST /api/debye: it decodes a plasma.Request,
// validates it and returns the full evaluation as JSON. Any input
// violation produces a 400 with an {"error": "..."} body.
func (s *Server) handleDebye(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, errMethodNotAllowed("POST"))
		return
	}
	body, err := readBody(r, maxBodyBytes)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req plasma.Request
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, errMalformed("debye request", err))
		return
	}
	in, err := plasma.ParseRequest(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	res := plasma.Evaluate(in)
	plasma.BindEvalLive(in.Key(), res.DebyeLength)
	writeJSON(w, http.StatusOK, plasma.ToResponse(res))
}

// errMalformed wraps a JSON decode failure so the response message
// stays short and the underlying cause is kept in the error chain.
func errMalformed(kind string, err error) error {
	return &APIError{Message: "malformed " + kind + ": " + err.Error()}
}

// isInputError reports whether the error represents a bad request
// rather than an internal failure, so the handler can choose the
// right status code.
func isInputError(err error) bool {
	return errors.Is(err, plasma.ErrInvalidRequest)
}
