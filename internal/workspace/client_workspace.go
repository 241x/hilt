package workspace

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/241x/hilt/internal/client"
	"github.com/241x/hilt/pkg/crontab"
	"github.com/241x/hilt/pkg/sqlparser"
	"github.com/rs/zerolog"
)

type ClientWorkspace struct {
	client *client.Client
	logger zerolog.Logger
}

func NewClient(hostURL string, logger zerolog.Logger) (*ClientWorkspace, error) {
	c, err := client.New(hostURL)
	if err != nil {
		return nil, fmt.Errorf("create client: %w", err)
	}
	return &ClientWorkspace{client: c, logger: logger}, nil
}

func (w *ClientWorkspace) Health(ctx context.Context) error {
	resp, err := w.client.Get(ctx, "/v1/health")
	if err != nil {
		return fmt.Errorf("health check: %w", err)
	}
	defer resp.Body.Close()
	return nil
}

func (w *ClientWorkspace) TimestampNow(ctx context.Context) (*TimestampNowResult, error) {
	resp, err := w.client.Get(ctx, "/v1/timestamp/now")
	if err != nil {
		return nil, fmt.Errorf("timestamp now: %w", err)
	}
	defer resp.Body.Close()
	var result TimestampNowResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (w *ClientWorkspace) TimestampToFormatted(ctx context.Context, ts int64) (string, error) {
	body, err := json.Marshal(map[string]int64{"timestamp": ts})
	if err != nil {
		return "", err
	}
	resp, err := w.client.Post(ctx, "/v1/timestamp/to-formatted", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("timestamp to-formatted: %w", err)
	}
	defer resp.Body.Close()
	var result struct {
		Formatted string `json:"formatted"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	return result.Formatted, nil
}

func (w *ClientWorkspace) TimestampToTimestamp(ctx context.Context, formatted string) (int64, error) {
	body, err := json.Marshal(map[string]string{"formatted": formatted})
	if err != nil {
		return 0, err
	}
	resp, err := w.client.Post(ctx, "/v1/timestamp/to-timestamp", "application/json", bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("timestamp to-timestamp: %w", err)
	}
	defer resp.Body.Close()
	var result struct {
		Timestamp int64 `json:"timestamp"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}
	return result.Timestamp, nil
}

func (w *ClientWorkspace) JSONPrettyPrint(ctx context.Context, text string) (string, error) {
	return w.postText(ctx, "/v1/json/pretty-print", text)
}

func (w *ClientWorkspace) JSONMinify(ctx context.Context, text string) (string, error) {
	return w.postText(ctx, "/v1/json/minify", text)
}

func (w *ClientWorkspace) JSONValidate(ctx context.Context, text string) bool {
	resp, err := w.postJSON(ctx, "/v1/json/validate", map[string]string{"text": text})
	if err != nil {
		w.logger.Error().Err(err).Msg("json validate request failed")
		return false
	}
	defer resp.Body.Close()
	var r struct {
		Valid bool `json:"valid"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		w.logger.Error().Err(err).Msg("json validate decode failed")
		return false
	}
	return r.Valid
}

func (w *ClientWorkspace) JSONEscape(ctx context.Context, s string) string {
	result, err := w.postText(ctx, "/v1/json/escape", s)
	if err != nil {
		w.logger.Error().Err(err).Msg("json escape failed")
		return ""
	}
	return result
}

func (w *ClientWorkspace) JSONUnescape(ctx context.Context, s string) (string, error) {
	return w.postText(ctx, "/v1/json/unescape", s)
}

func (w *ClientWorkspace) Data2SQLTable(ctx context.Context, text string) [][]string {
	resp, err := w.postJSON(ctx, "/v1/data2sql/to-table", map[string]string{"text": text})
	if err != nil {
		w.logger.Error().Err(err).Msg("data2sql table request failed")
		return nil
	}
	defer resp.Body.Close()
	var r [][]string
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		w.logger.Error().Err(err).Msg("data2sql table decode failed")
		return nil
	}
	return r
}

func (w *ClientWorkspace) Data2SQLInsert(ctx context.Context, text, table string) []string {
	return w.postTextLines(ctx, "/v1/data2sql/to-insert", map[string]string{"text": text, "table": table})
}

func (w *ClientWorkspace) Data2SQLUpdate(ctx context.Context, text, table string, whereCols []string) []string {
	return w.postTextLines(ctx, "/v1/data2sql/to-update", map[string]string{"text": text, "table": table, "where": strings.Join(whereCols, ",")})
}

func (w *ClientWorkspace) CrontabAnalyze(ctx context.Context, text string, startTime, endTime time.Time, unit crontab.TimeUnit) (*crontab.Result, error) {
	unitStr := "minute"
	switch unit {
	case crontab.UnitHour:
		unitStr = "hour"
	case crontab.UnitDay:
		unitStr = "day"
	}
	body, err := json.Marshal(map[string]string{
		"text":      text,
		"startTime": startTime.Format("2006-01-02 15:04:05"),
		"endTime":   endTime.Format("2006-01-02 15:04:05"),
		"timeUnit":  unitStr,
	})
	if err != nil {
		return nil, err
	}
	resp, err := w.client.Post(ctx, "/v1/crontab/analyze", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("crontab analyze: %w", err)
	}
	defer resp.Body.Close()
	var r crontab.Result
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (w *ClientWorkspace) SQLParserParse(ctx context.Context, sql string) []*sqlparser.Table {
	body, err := json.Marshal(map[string]string{"text": sql})
	if err != nil {
		w.logger.Error().Err(err).Msg("sqlparser parse marshal failed")
		return nil
	}
	resp, err := w.client.Post(ctx, "/v1/sql/parse", "application/json", bytes.NewReader(body))
	if err != nil {
		w.logger.Error().Err(err).Msg("sqlparser parse request failed")
		return nil
	}
	defer resp.Body.Close()
	var tables []*sqlparser.Table
	if err := json.NewDecoder(resp.Body).Decode(&tables); err != nil {
		w.logger.Error().Err(err).Msg("sqlparser parse decode failed")
		return nil
	}
	return tables
}

func (w *ClientWorkspace) SQLParserYii2(ctx context.Context, sql string) string {
	result, err := w.postText(ctx, "/v1/sql/yii2", sql)
	if err != nil {
		w.logger.Error().Err(err).Msg("sqlparser yii2 failed")
		return ""
	}
	return result
}

func (w *ClientWorkspace) SQLParserGorm(ctx context.Context, sql string) string {
	result, err := w.postText(ctx, "/v1/sql/gorm", sql)
	if err != nil {
		w.logger.Error().Err(err).Msg("sqlparser gorm failed")
		return ""
	}
	return result
}

func (w *ClientWorkspace) Shutdown() error {
	w.logger.Info().Msg("client workspace shutdown")
	return nil
}

func (w *ClientWorkspace) postText(ctx context.Context, path, text string) (string, error) {
	body, err := json.Marshal(map[string]string{"text": text})
	if err != nil {
		return "", err
	}
	resp, err := w.client.Post(ctx, path, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (w *ClientWorkspace) postJSON(ctx context.Context, path string, data any) (*http.Response, error) {
	body, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return w.client.Post(ctx, path, "application/json", bytes.NewReader(body))
}

func (w *ClientWorkspace) postTextLines(ctx context.Context, path string, data any) []string {
	body, err := json.Marshal(data)
	if err != nil {
		w.logger.Error().Err(err).Str("path", path).Msg("postTextLines marshal failed")
		return nil
	}
	resp, err := w.client.Post(ctx, path, "application/json", bytes.NewReader(body))
	if err != nil {
		w.logger.Error().Err(err).Str("path", path).Msg("postTextLines request failed")
		return nil
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		w.logger.Error().Err(err).Str("path", path).Msg("postTextLines read failed")
		return nil
	}
	lines := strings.Split(string(b), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "# ok") {
		return lines[1:]
	}
	return nil
}

var _ Workspace = (*ClientWorkspace)(nil)
