//go:build windows

package addr

import (
	"fmt"
	"os/user"
)

func DefaultHost() string {
	u, err := user.Current()
	uid := "0"
	if err == nil {
		uid = u.Uid
	}
	return fmt.Sprintf("npipe:////./pipe/hilt-%s", uid)
}

func DefaultPort() (string, error) {
	u, err := user.Current()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("hilt-%s", u.Uid), nil
}
