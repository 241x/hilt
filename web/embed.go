package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed *
var assets embed.FS

func FS() http.FileSystem {
	sub, err := fs.Sub(assets, ".")
	if err != nil {
		panic(err)
	}
	return http.FS(sub)
}
