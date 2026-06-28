package handler

import (
	"net/http"

	"github.com/241x/hilt/internal/service"
)

func RegisterSQLParserRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/sql/parse", HandleSQLParse)
	mux.HandleFunc("POST /v1/sql/yii2", HandleSQLYii2)
	mux.HandleFunc("POST /v1/sql/gorm", HandleSQLGorm)
}

func HandleSQLParse(w http.ResponseWriter, r *http.Request) {
	text, err := readTextBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	tables := service.SQLParserParse(text)
	writeJSON(w, http.StatusOK, tables)
}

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
