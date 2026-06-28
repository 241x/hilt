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

// HandleJSONPrettyPrint godoc
// @Summary      Pretty-print JSON
// @Tags         json
// @Accept       json
// @Produce      plain
// @Param        body  body  object{text=string}  true  "Raw text"
// @Success      200   {string}  string
// @Router       /v1/json/pretty-print [post]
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

// HandleJSONMinify godoc
// @Summary      Minify JSON
// @Tags         json
// @Accept       json
// @Produce      plain
// @Param        body  body  object{text=string}  true  "Raw text"
// @Success      200   {string}  string
// @Router       /v1/json/minify [post]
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

// HandleJSONValidate godoc
// @Summary      Validate JSON
// @Tags         json
// @Accept       json
// @Produce      json
// @Param        body  body  object{text=string}  true  "JSON text"
// @Success      200   {object}  map[string]bool
// @Router       /v1/json/validate [post]
func HandleJSONValidate(w http.ResponseWriter, r *http.Request) {
	text, err := readTextBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"valid": service.JSONValidate(text)})
}

// HandleJSONEscape godoc
// @Summary      Escape JSON string
// @Tags         json
// @Accept       json
// @Produce      plain
// @Param        body  body  object{text=string}  true  "Text to escape"
// @Success      200   {string}  string
// @Router       /v1/json/escape [post]
func HandleJSONEscape(w http.ResponseWriter, r *http.Request) {
	text, err := readTextBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(service.JSONEscape(text)))
}

// HandleJSONUnescape godoc
// @Summary      Unescape JSON string
// @Tags         json
// @Accept       json
// @Produce      plain
// @Param        body  body  object{text=string}  true  "Text to unescape"
// @Success      200   {string}  string
// @Router       /v1/json/unescape [post]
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
