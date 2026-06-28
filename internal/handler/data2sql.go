package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/241x/hilt/internal/service"
)

func RegisterData2SQLRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/data2sql/to-table", HandleData2Table)
	mux.HandleFunc("POST /v1/data2sql/to-insert", HandleData2Insert)
	mux.HandleFunc("POST /v1/data2sql/to-update", HandleData2Update)
}

// HandleData2Table godoc
// @Summary      Table data to JSON
// @Tags         data2sql
// @Accept       json
// @Produce      json
// @Param        body  body  object{text=string}  true  "Table text"
// @Success      200   {object}  [][]string
// @Router       /v1/data2sql/to-table [post]
func HandleData2Table(w http.ResponseWriter, r *http.Request) {
	text, err := readTextBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, service.Data2SQLTable(text))
}

// HandleData2Insert godoc
// @Summary      Table data to INSERT SQL
// @Tags         data2sql
// @Accept       json
// @Produce      plain
// @Param        body  body  object{text=string,table=string}  true  "Table text and name"
// @Success      200   {string}  string
// @Router       /v1/data2sql/to-insert [post]
func HandleData2Insert(w http.ResponseWriter, r *http.Request) {
	req, err := readData2SQLBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	results := service.Data2SQLInsert(req.Text, req.Table)
	if len(results) == 0 {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("# 失败"))
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("# ok!!! 完成\n"))
	for _, s := range results {
		w.Write([]byte(s + "\n"))
	}
}

// HandleData2Update godoc
// @Summary      Table data to UPDATE SQL
// @Tags         data2sql
// @Accept       json
// @Produce      plain
// @Param        body  body  object{text=string,table=string,where=string}  true  "Table text, name, where cols"
// @Success      200   {string}  string
// @Router       /v1/data2sql/to-update [post]
func HandleData2Update(w http.ResponseWriter, r *http.Request) {
	req, err := readData2SQLBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	results := service.Data2SQLUpdate(req.Text, req.Table, splitComma(req.Where))
	if len(results) == 0 {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("# 失败"))
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("# ok!!! 完成\n"))
	for _, s := range results {
		w.Write([]byte(s + "\n"))
	}
}

type data2SQLReq struct {
	Text  string `json:"text"`
	Table string `json:"table"`
	Where string `json:"where"`
}

func readData2SQLBody(r *http.Request) (*data2SQLReq, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	var req data2SQLReq
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, err
	}
	return &req, nil
}

func splitComma(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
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
