//go:build !windows

package netutil

import (
	"fmt"
	"net"
)

func listenPipe(address string) (net.Listener, error) {
	return nil, fmt.Errorf("named pipe not supported on this platform")
}
