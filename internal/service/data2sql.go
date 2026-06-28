package service

import (
	"github.com/241x/hilt/pkg/sqlgen"
	"github.com/241x/hilt/pkg/tableparser"
)

func Data2SQLTable(text string) [][]string {
	tbl := tableparser.Parse(tableparser.TrimBeforeMarker(text))
	rows := tbl.AllRows()
	return sqlgen.ReplaceNULLWithEmpty(rows)
}

func Data2SQLInsert(text, table string) []string {
	if table == "" {
		table = "table_name"
	}
	tbl := tableparser.Parse(tableparser.TrimBeforeMarker(text))
	rows := tbl.AllRows()
	if len(rows) < 2 {
		return nil
	}
	return sqlgen.InsertStatements(table, rows)
}

func Data2SQLUpdate(text, table string, whereCols []string) []string {
	if table == "" {
		table = "table_name"
	}
	if len(whereCols) == 0 {
		whereCols = []string{"id"}
	}
	tbl := tableparser.Parse(tableparser.TrimBeforeMarker(text))
	rows := tbl.AllRows()
	if len(rows) < 2 {
		return nil
	}
	return sqlgen.UpdateStatements(table, whereCols, rows)
}
