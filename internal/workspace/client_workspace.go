package workspace

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/241x/hilt/internal/client"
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
	body, _ := json.Marshal(map[string]int64{"timestamp": ts})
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
	body, _ := json.Marshal(map[string]string{"formatted": formatted})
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

func (w *ClientWorkspace) ListTools(ctx context.Context) ([]ToolInfo, error) {
	return nil, nil
}

func (w *ClientWorkspace) Shutdown() error {
	w.logger.Info().Msg("client workspace shutdown")
	return nil
}

var _ Workspace = (*ClientWorkspace)(nil)
