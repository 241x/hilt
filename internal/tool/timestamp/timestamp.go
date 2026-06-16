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
	return "Timestamp conversion tool"
}

func (t *TimestampTool) Routes() []tool.Route {
	return []tool.Route{
		{Method: http.MethodGet, Path: "GET /v1/timestamp/now", Handler: t.handleNow},
		{Method: http.MethodPost, Path: "POST /v1/timestamp/to-formatted", Handler: t.handleToFormatted},
		{Method: http.MethodPost, Path: "POST /v1/timestamp/to-timestamp", Handler: t.handleToTimestamp},
	}
}

// handleNow godoc
// @Summary      Get current timestamp
// @Description  Returns the current time as unix timestamp and formatted string.
// @Tags         timestamp
// @Produce      json
// @Success      200  {object}  map[string]any
// @Router       /v1/timestamp/now [get]
func (t *TimestampTool) handleNow(w http.ResponseWriter, r *http.Request) {
	unix, formatted := Now()
	writeJSON(w, http.StatusOK, map[string]any{
		"unix":      unix,
		"formatted": formatted,
	})
}

// handleToFormatted godoc
// @Summary      Convert timestamp to formatted time
// @Description  Converts a unix timestamp to formatted string.
// @Tags         timestamp
// @Accept       json
// @Produce      json
// @Param        body  body  object{timestamp=int64}  true  "Timestamp"
// @Success      200   {object}  map[string]string
// @Router       /v1/timestamp/to-formatted [post]
func (t *TimestampTool) handleToFormatted(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Timestamp int64 `json:"timestamp"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"formatted": ToFormatted(req.Timestamp)})
}

// handleToTimestamp godoc
// @Summary      Convert formatted time to timestamp
// @Description  Converts a formatted time string to unix timestamp.
// @Tags         timestamp
// @Accept       json
// @Produce      json
// @Param        body  body  object{formatted=string}  true  "Formatted time"
// @Success      200   {object}  map[string]int64
// @Router       /v1/timestamp/to-timestamp [post]
func (t *TimestampTool) handleToTimestamp(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Formatted string `json:"formatted"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	ts, err := ToTimestamp(req.Formatted)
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
