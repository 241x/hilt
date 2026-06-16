package client

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/241x/hilt/internal/addr"
)

type Client struct {
	h       *http.Client
	hostURL string
	scheme  string
	addr    string
}

func New(hostURL string) (*Client, error) {
	u, err := addr.ParseHostURL(hostURL)
	if err != nil {
		return nil, fmt.Errorf("parse host URL: %w", err)
	}

	c := &Client{
		hostURL: hostURL,
		scheme:  u.Scheme,
		addr:    u.Host,
	}

	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DisableCompression = c.scheme != "tcp"
	tr.DialContext = c.dialContext

	c.h = &http.Client{Transport: tr}

	return c, nil
}

func (c *Client) dialContext(ctx context.Context, _, _ string) (net.Conn, error) {
	d := net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}

	switch c.scheme {
	case "npipe":
		return dialPipeContext(ctx, c.addr)
	case "unix":
		return d.DialContext(ctx, "unix", c.addr)
	default:
		return d.DialContext(ctx, c.scheme, c.addr)
	}
}

func (c *Client) Do(req *http.Request) (*http.Response, error) {
	return c.h.Do(req)
}

func (c *Client) Get(ctx context.Context, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url(path), nil)
	if err != nil {
		return nil, err
	}
	return c.h.Do(req)
}

func (c *Client) Post(ctx context.Context, path string, contentType string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url(path), body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return c.h.Do(req)
}

func (c *Client) Subscribe(ctx context.Context, path string) (<-chan []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url(path), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "text/event-stream")

	resp, err := c.h.Do(req)
	if err != nil {
		return nil, fmt.Errorf("subscribe: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("subscribe: unexpected status %d", resp.StatusCode)
	}

	ch := make(chan []byte, 64)
	go readSSE(resp, ch)
	return ch, nil
}

func readSSE(resp *http.Response, ch chan<- []byte) {
	defer resp.Body.Close()
	defer close(ch)

	buf := make([]byte, 0, 4096)
	tmp := make([]byte, 1024)

	for {
		n, err := resp.Body.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
			for {
				idx := indexDoubleNewline(buf)
				if idx < 0 {
					break
				}
				event := parseSSEData(buf[:idx])
				buf = buf[idx+2:]
				if event != nil {
					ch <- event
				}
			}
		}
		if err != nil {
			return
		}
	}
}

func indexDoubleNewline(buf []byte) int {
	for i := 0; i < len(buf)-1; i++ {
		if buf[i] == '\n' && buf[i+1] == '\n' {
			return i
		}
	}
	return -1
}

func parseSSEData(event []byte) []byte {
	lines := splitLines(event)
	for _, line := range lines {
		if len(line) >= 6 && string(line[:6]) == "data: " {
			return line[6:]
		}
	}
	return nil
}

func splitLines(data []byte) [][]byte {
	var lines [][]byte
	start := 0
	for i, b := range data {
		if b == '\n' {
			if i > start {
				lines = append(lines, data[start:i])
			}
			start = i + 1
		}
	}
	if start < len(data) {
		lines = append(lines, data[start:])
	}
	return lines
}

func (c *Client) url(path string) string {
	return (&url.URL{Scheme: "http", Host: "localhost", Path: path}).String()
}
