package timestamp

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/241x/hilt/internal/tool"
)

const timeFormat = "2006-01-02 15:04:05"

type TimestampTool struct{}

func New() *TimestampTool {
	return &TimestampTool{}
}

func (t *TimestampTool) Name() string {
	return "timestamp"
}

func (t *TimestampTool) Description() string {
	return "Timestamp conversion tool — convert between unix timestamps and formatted time strings"
}

func (t *TimestampTool) Routes() []tool.Route {
	return []tool.Route{
		{Method: http.MethodGet, Path: "GET /v1/timestamp/now", Handler: t.handleNow},
		{Method: http.MethodPost, Path: "POST /v1/timestamp/to-formatted", Handler: t.handleToFormatted},
		{Method: http.MethodPost, Path: "POST /v1/timestamp/to-timestamp", Handler: t.handleToTimestamp},
	}
}

func Now() (int64, string) {
	now := time.Now()
	return now.Unix(), now.Format(timeFormat)
}

func ToFormatted(ts int64) string {
	return time.Unix(ts, 0).Format(timeFormat)
}

func ToTimestamp(formatted string) (int64, error) {
	t, err := time.Parse(timeFormat, formatted)
	if err != nil {
		return 0, err
	}
	return t.Unix(), nil
}

type nowResponse struct {
	Unix      int64  `json:"unix"`
	Formatted string `json:"formatted"`
}

type toFormattedRequest struct {
	Timestamp int64 `json:"timestamp"`
}

type toFormattedResponse struct {
	Formatted string `json:"formatted"`
}

type toTimestampRequest struct {
	Formatted string `json:"formatted"`
}

type toTimestampResponse struct {
	Timestamp int64 `json:"timestamp"`
}

// handleNow godoc
// @Summary      Get current timestamp
// @Description  Returns the current time as both unix timestamp and formatted string
// @Tags         timestamp
// @Produce      json
// @Success      200  {object}  nowResponse
// @Router       /v1/timestamp/now [get]
func (t *TimestampTool) handleNow(w http.ResponseWriter, r *http.Request) {
	unix, formatted := Now()
	writeJSON(w, http.StatusOK, nowResponse{Unix: unix, Formatted: formatted})
}

// handleToFormatted godoc
// @Summary      Convert timestamp to formatted time
// @Description  Converts a unix timestamp to a formatted time string (2006-01-02 15:04:05)
// @Tags         timestamp
// @Accept       json
// @Produce      json
// @Param        body  body      toFormattedRequest  true  "Timestamp to convert"
// @Success      200   {object}  toFormattedResponse
// @Router       /v1/timestamp/to-formatted [post]
func (t *TimestampTool) handleToFormatted(w http.ResponseWriter, r *http.Request) {
	var req toFormattedRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	writeJSON(w, http.StatusOK, toFormattedResponse{Formatted: ToFormatted(req.Timestamp)})
}

// handleToTimestamp godoc
// @Summary      Convert formatted time to timestamp
// @Description  Converts a formatted time string to a unix timestamp
// @Tags         timestamp
// @Accept       json
// @Produce      json
// @Param        body  body      toTimestampRequest  true  "Formatted time to convert"
// @Success      200   {object}  toTimestampResponse
// @Failure      400   {object}  map[string]string
// @Router       /v1/timestamp/to-timestamp [post]
func (t *TimestampTool) handleToTimestamp(w http.ResponseWriter, r *http.Request) {
	var req toTimestampRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	ts, err := ToTimestamp(req.Formatted)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, toTimestampResponse{Timestamp: ts})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
