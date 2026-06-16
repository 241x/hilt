package addr

import (
	"net/url"
	"strings"
)

func ParseHostURL(host string) (*url.URL, error) {
	scheme, addrPortion, _ := strings.Cut(host, "://")
	u := &url.URL{Scheme: scheme, Host: addrPortion}

	if scheme == "tcp" {
		hostStr, _, _ := strings.Cut(addrPortion, ":")
		if hostStr != "" {
			u.Host = addrPortion
		}
	}

	return u, nil
}
