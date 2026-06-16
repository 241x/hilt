//go:build windows

package netutil

import (
	"fmt"
	"net"
)

func listenUnix(address string) (net.Listener, error) {
	return nil, fmt.Errorf("unix socket not supported on Windows")
}
