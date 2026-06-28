package handler

import (
	"encoding/json"
	"net/http"

	"github.com/241x/hilt/internal/service"
)

func RegisterTimestampRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/timestamp/now", HandleTimestampNow)
	mux.HandleFunc("POST /v1/timestamp/to-formatted", HandleTimestampToFormatted)
	mux.HandleFunc("POST /v1/timestamp/to-timestamp", HandleTimestampToTimestamp)
}

func HandleTimestampNow(w http.ResponseWriter, r *http.Request) {
	result := service.TimestampNow()
	writeJSON(w, http.StatusOK, map[string]any{
		"unix":      result.Unix,
		"formatted": result.Formatted,
	})
}

func HandleTimestampToFormatted(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Timestamp int64 `json:"timestamp"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"formatted": service.TimestampToFormatted(req.Timestamp)})
}

func HandleTimestampToTimestamp(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Formatted string `json:"formatted"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	ts, err := service.TimestampToTimestamp(req.Formatted)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"timestamp": ts})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		json.NewEncoder(w).Encode(v)
	}
}
