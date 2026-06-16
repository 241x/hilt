package client

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/241x/hilt/internal/addr"
)

type Client struct {
	h       *http.Client
	hostURL string
	scheme  string
}

func New(hostURL string) (*Client, error) {
	u, err := addr.ParseHostURL(hostURL)
	if err != nil {
		return nil, fmt.Errorf("parse host URL: %w", err)
	}

	c := &Client{
		hostURL: hostURL,
		scheme:  u.Scheme,
	}

	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DisableCompression = c.scheme != "tcp"
	tr.DialContext = c.dialContext

	c.h = &http.Client{Transport: tr}

	return c, nil
}

func (c *Client) dialContext(ctx context.Context, _, _ string) (net.Conn, error) {
	d := net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}

	u, _ := addr.ParseHostURL(c.hostURL)

	switch c.scheme {
	case "npipe":
		return dialPipeContext(ctx, u.Host)
	case "unix":
		return d.DialContext(ctx, "unix", u.Host)
	default:
		return d.DialContext(ctx, c.scheme, u.Host)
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

func (c *Client) Post(ctx context.Context, path string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url(path), body)
	if err != nil {
		return nil, err
	}
	return c.h.Do(req)
}

func (c *Client) url(path string) string {
	return fmt.Sprintf("http://hilt%s", path)
}
