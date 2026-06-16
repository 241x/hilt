//go:build !windows

package client

import (
	"context"
	"net"
	"syscall"
)

func dialPipeContext(ctx context.Context, address string) (net.Conn, error) {
	return nil, syscall.EAFNOSUPPORT
}
