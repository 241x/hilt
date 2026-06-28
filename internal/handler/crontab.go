package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/241x/hilt/internal/service"
	"github.com/241x/hilt/pkg/crontab"
)

func RegisterCrontabRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/crontab/analyze", HandleCrontabAnalyze)
}

// HandleCrontabAnalyze godoc
// @Summary      Analyze crontab configuration
// @Description  Parses crontab text and returns execution counts per time slot.
// @Tags         crontab
// @Accept       json
// @Produce      json
// @Param        body  body  object{content=string,startTime=string,endTime=string,timeUnit=string}  true  "Crontab config"
// @Success      200   {object}  map[string]any
// @Router       /v1/crontab/analyze [post]
func HandleCrontabAnalyze(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content   string `json:"content"`
		StartTime string `json:"startTime"`
		EndTime   string `json:"endTime"`
		TimeUnit  string `json:"timeUnit"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	var unit crontab.TimeUnit
	switch req.TimeUnit {
	case "day":
		unit = crontab.UnitDay
	case "hour":
		unit = crontab.UnitHour
	default:
		unit = crontab.UnitMinute
	}

	startTime, err := time.ParseInLocation("2006-01-02 15:04:05", req.StartTime, time.Local)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid start time: " + err.Error()})
		return
	}
	endTime, err := time.ParseInLocation("2006-01-02 15:04:05", req.EndTime, time.Local)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid end time: " + err.Error()})
		return
	}

	result, err := service.CrontabAnalyze(req.Content, startTime, endTime, unit)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	body := buildCrontabBody(result)
	writeJSON(w, http.StatusOK, map[string]any{
		"head": result.Head,
		"body": body,
	})
}

func buildCrontabBody(r *crontab.Result) []map[string]any {
	data := make([]map[string]any, 0, len(r.Rows))
	for _, line := range r.Rows {
		item := map[string]any{
			"cmd":  line.Cmd,
			"exp":  line.Exp,
			"stat": make([]map[string]any, 0, len(line.Stat)),
		}
		stats := item["stat"].([]map[string]any)
		for k, v := range line.Stat {
			stats = append(stats, map[string]any{
				"k": r.Head[k],
				"v": v,
			})
		}
		item["stat"] = stats
		data = append(data, item)
	}
	return data
}
