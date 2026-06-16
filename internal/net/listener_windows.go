//go:build windows

package netutil

import (
	"net"

	"github.com/Microsoft/go-winio"
)

func listenPipe(address string) (net.Listener, error) {
	cfg := &winio.PipeConfig{
		MessageMode:      true,
		InputBufferSize:  65536,
		OutputBufferSize: 65536,
	}
	return winio.ListenPipe(address, cfg)
}
