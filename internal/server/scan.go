package server

import (
	"encoding/json"
	"net/http"

	"debye-pl/internal/scan"
)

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
	res = scan.HoldCurveLive(res)
	stats = scan.ComputeStats(res)
	writeJSON(w, http.StatusOK, scan.BuildResponse(res, stats))
}
