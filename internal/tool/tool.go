package tool

import "net/http"

type Route struct {
	Method  string
	Path    string
	Handler http.HandlerFunc
}

type Tool interface {
	Name() string
	Description() string
	Routes() []Route
}
