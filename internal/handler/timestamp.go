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

// HandleTimestampNow godoc
// @Summary      Get current timestamp
// @Description  Returns the current time as unix timestamp and formatted string.
// @Tags         timestamp
// @Produce      json
// @Success      200  {object}  map[string]any
// @Router       /v1/timestamp/now [get]
func HandleTimestampNow(w http.ResponseWriter, r *http.Request) {
	result := service.TimestampNow()
	writeJSON(w, http.StatusOK, map[string]any{
		"unix":      result.Unix,
		"formatted": result.Formatted,
	})
}

// HandleTimestampToFormatted godoc
// @Summary      Convert timestamp to formatted time
// @Description  Converts a unix timestamp to formatted string.
// @Tags         timestamp
// @Accept       json
// @Produce      json
// @Param        body  body  object{timestamp=int64}  true  "Timestamp"
// @Success      200   {object}  map[string]string
// @Router       /v1/timestamp/to-formatted [post]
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

// HandleTimestampToTimestamp godoc
// @Summary      Convert formatted time to timestamp
// @Description  Converts a formatted time string to unix timestamp.
// @Tags         timestamp
// @Accept       json
// @Produce      json
// @Param        body  body  object{formatted=string}  true  "Formatted time"
// @Success      200   {object}  map[string]int64
// @Router       /v1/timestamp/to-timestamp [post]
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
