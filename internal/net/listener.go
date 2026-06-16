package netutil

import (
	"fmt"
	"net"

	"github.com/241x/hilt/internal/addr"
)

func Listen(hostURL string) (net.Listener, error) {
	u, err := addr.ParseHostURL(hostURL)
	if err != nil {
		return nil, fmt.Errorf("parse host URL: %w", err)
	}

	switch u.Scheme {
	case "unix":
		return listenUnix(u.Host)
	case "npipe":
		return listenPipe(u.Host)
	case "tcp":
		return net.Listen("tcp", u.Host)
	default:
		return nil, fmt.Errorf("unsupported network: %s", u.Scheme)
	}
}
