package handler

import (
	"net/http"

	"github.com/241x/hilt/internal/service"
)

func RegisterSQLParserRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/sqlparser/parse", HandleSQLParse)
	mux.HandleFunc("POST /v1/sqlparser/yii2", HandleSQLYii2)
	mux.HandleFunc("POST /v1/sqlparser/gorm", HandleSQLGorm)
}

// HandleSQLParse godoc
// @Summary      Parse CREATE TABLE SQL
// @Description  Parses MySQL CREATE TABLE statements into structured data.
// @Tags         sqlparser
// @Accept       json
// @Produce      json
// @Param        body  body  object{sql=string}  true  "SQL text"
// @Success      200   {object}  map[string]any
// @Router       /v1/sqlparser/parse [post]
func HandleSQLParse(w http.ResponseWriter, r *http.Request) {
	text, err := readTextBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	tables := service.SQLParserParse(text)
	writeJSON(w, http.StatusOK, tables)
}

// HandleSQLYii2 godoc
// @Summary      Generate Yii2 migration code
// @Description  Generates Yii2 migration PHP code from CREATE TABLE SQL.
// @Tags         sqlparser
// @Accept       json
// @Produce      plain
// @Param        body  body  object{sql=string}  true  "SQL text"
// @Success      200   {string}  string
// @Router       /v1/sqlparser/yii2 [post]
func HandleSQLYii2(w http.ResponseWriter, r *http.Request) {
	text, err := readTextBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	tables := service.SQLParserParse(text)
	result := service.SQLParserYii2(tables)
	if result == "" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("// 建表SQL解析失败"))
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("// ok!!!, 完成\n" + result))
}

// HandleSQLGorm godoc
// @Summary      Generate GORM model code
// @Description  Generates GORM model Go code from CREATE TABLE SQL.
// @Tags         sqlparser
// @Accept       json
// @Produce      plain
// @Param        body  body  object{sql=string}  true  "SQL text"
// @Success      200   {string}  string
// @Router       /v1/sqlparser/gorm [post]
func HandleSQLGorm(w http.ResponseWriter, r *http.Request) {
	text, err := readTextBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	tables := service.SQLParserParse(text)
	result := service.SQLParserGorm(tables)
	if result == "" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("// 建表SQL解析失败"))
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("// ok!!!, 完成\n" + result))
}
