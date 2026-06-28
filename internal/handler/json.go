package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/241x/hilt/pkg/jsonfmt"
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
// @Description  Extracts JSON from text and formats with indentation.
// @Tags         json
// @Accept       json
// @Produce      plain
// @Param        body  body  object{text=string}  true  "Raw text containing JSON"
// @Success      200   {string}  string
// @Router       /v1/json/pretty-print [post]
func HandleJSONPrettyPrint(w http.ResponseWriter, r *http.Request) {
	text, err := readTextBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	extracted := jsonfmt.ExtractJSON(text)
	result, err := jsonfmt.PrettyPrint(extracted)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}

// HandleJSONMinify godoc
// @Summary      Minify JSON
// @Description  Extracts JSON from text and compresses to a single line.
// @Tags         json
// @Accept       json
// @Produce      plain
// @Param        body  body  object{text=string}  true  "Raw text containing JSON"
// @Success      200   {string}  string
// @Router       /v1/json/minify [post]
func HandleJSONMinify(w http.ResponseWriter, r *http.Request) {
	text, err := readTextBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	extracted := jsonfmt.ExtractJSON(text)
	result, err := jsonfmt.Minify(extracted)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}

// HandleJSONValidate godoc
// @Summary      Validate JSON
// @Description  Checks whether the given text is valid JSON.
// @Tags         json
// @Accept       json
// @Produce      json
// @Param        body  body  object{text=string}  true  "JSON text to validate"
// @Success      200   {object}  map[string]bool
// @Router       /v1/json/validate [post]
func HandleJSONValidate(w http.ResponseWriter, r *http.Request) {
	text, err := readTextBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	valid := jsonfmt.Validate(text)
	writeJSON(w, http.StatusOK, map[string]bool{"valid": valid})
}

// HandleJSONEscape godoc
// @Summary      Escape JSON string
// @Description  Escapes special characters for JSON embedding.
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
	w.Write([]byte(jsonfmt.Escape(text)))
}

// HandleJSONUnescape godoc
// @Summary      Unescape JSON string
// @Description  Removes JSON escape sequences from text.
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
	result, err := jsonfmt.Unescape(text)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}

func readTextBody(r *http.Request) (string, error) {
	var req struct {
		Text string `json:"text"`
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return "", err
	}
	if err := json.Unmarshal(body, &req); err != nil {
		return "", err
	}
	return req.Text, nil
}
