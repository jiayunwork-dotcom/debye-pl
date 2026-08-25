package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"debye-pl/internal/plasma"
)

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
	res = plasma.HoldLDLive(res)
	writeJSON(w, http.StatusOK, plasma.ToResponse(res))
}

func errMalformed(kind string, err error) error {
	return &APIError{Message: "malformed " + kind + ": " + err.Error()}
}

func isInputError(err error) bool {
	return errors.Is(err, plasma.ErrInvalidRequest)
}
