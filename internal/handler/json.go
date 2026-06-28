package handler

import (
	"net/http"

	"github.com/241x/hilt/internal/service"
)

func RegisterJSONRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/json/pretty-print", HandleJSONPrettyPrint)
	mux.HandleFunc("POST /v1/json/minify", HandleJSONMinify)
	mux.HandleFunc("POST /v1/json/validate", HandleJSONValidate)
	mux.HandleFunc("POST /v1/json/escape", HandleJSONEscape)
	mux.HandleFunc("POST /v1/json/unescape", HandleJSONUnescape)
}

func HandleJSONPrettyPrint(w http.ResponseWriter, r *http.Request) {
	text, err := readTextBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	result, err := service.JSONPrettyPrint(text)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}

func HandleJSONMinify(w http.ResponseWriter, r *http.Request) {
	text, err := readTextBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	result, err := service.JSONMinify(text)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}

func HandleJSONValidate(w http.ResponseWriter, r *http.Request) {
	text, err := readTextBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"valid": service.JSONValidate(text)})
}

func HandleJSONEscape(w http.ResponseWriter, r *http.Request) {
	text, err := readTextBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(service.JSONEscape(text)))
}

func HandleJSONUnescape(w http.ResponseWriter, r *http.Request) {
	text, err := readTextBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	result, err := service.JSONUnescape(text)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}
