package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/241x/hilt/internal/client"
)

func waitForServer(host string) error {
	c, err := client.New(host)
	if err != nil {
		return fmt.Errorf("create probe client: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		resp, err := c.Get(ctx, "/v1/health")
		if err == nil {
			resp.Body.Close()
			return nil
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("server not reachable at %s", host)
		case <-ticker.C:
		}
	}
}
