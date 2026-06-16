//go:build !windows

package addr

import (
	"fmt"
	"os/user"
	"strconv"
)

func DefaultHost() string {
	u, err := user.Current()
	uid := "0"
	if err == nil {
		uid = u.Uid
	}
	return fmt.Sprintf("unix:///tmp/hilt-%s.sock", uid)
}

func DefaultPort() (string, error) {
	u, err := user.Current()
	if err != nil {
		return "", err
	}
	uid, err := strconv.Atoi(u.Uid)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("hilt-%d", uid), nil
}
