package server

import (
	"encoding/json"
	"net/http"

	"debye-pl/internal/scan"
)

// handleScan serves POST /api/scan: it builds a density sweep from
// the request options, runs it and returns the curve plus the log-log
// slope. The curve is always computed server side; the frontend only
// plots what the API returns.
func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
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
	var req scan.APIRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, errMalformed("scan request", err))
		return
	}
	scanner, err := scan.New(req.ToOptions())
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	res, stats, err := scanner.RunSummarised()
	if err != nil {
		if isInputError(err) {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, scan.BuildResponse(res, stats))
}
