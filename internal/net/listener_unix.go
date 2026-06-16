//go:build !windows

package netutil

import (
	"net"
	"os"
	"syscall"
)

func listenUnix(address string) (net.Listener, error) {
	if err := removeStaleSocket(address); err != nil {
		return nil, err
	}
	return net.Listen("unix", address)
}

func removeStaleSocket(address string) error {
	conn, err := net.DialTimeout("unix", address, 0)
	if err == nil {
		conn.Close()
		return &net.OpError{Op: "listen", Net: "unix", Addr: &net.UnixAddr{Name: address, Net: "unix"}, Err: syscall.EADDRINUSE}
	}
	if isStaleSocketErr(err) {
		os.Remove(address)
	}
	return nil
}

func isStaleSocketErr(err error) bool {
	opErr, ok := err.(*net.OpError)
	if !ok {
		return false
	}
	sysErr, ok := opErr.Err.(*os.SyscallError)
	if !ok {
		return false
	}
	return sysErr.Err == syscall.ECONNREFUSED || sysErr.Err == syscall.ENOENT
}
