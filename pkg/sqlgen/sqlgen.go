package sqlgen

import "strings"

// escapeSQL 转义 SQL 字符串中的特殊字符
func escapeSQL(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "'", "\\'")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\x00", "\\0")
	return s
}

// InsertStatements 生成 INSERT SQL 语句
func InsertStatements(table string, rows [][]string) []string {
	if len(rows) < 2 {
		return nil
	}

	headers := rows[0]
	data := rows[1:]
	results := make([]string, 0, len(data))

	for _, row := range data {
		var cols, vals []string
		for j, cell := range row {
			if cell == "NULL" {
				continue
			}
			header := ""
			if j < len(headers) {
				header = strings.TrimSpace(headers[j])
			}
			cols = append(cols, "`"+header+"`")
			vals = append(vals, "'"+escapeSQL(cell)+"'")
		}
		if len(cols) > 0 && len(vals) > 0 {
			sql := "INSERT INTO `" + table + "` (" + strings.Join(cols, ", ") + ") VALUES (" + strings.Join(vals, ", ") + ");"
			results = append(results, sql)
		}
	}

	return results
}

// UpdateStatements 生成 UPDATE SQL 语句
func UpdateStatements(table string, whereCols []string, rows [][]string) []string {
	if len(rows) < 2 {
		return nil
	}

	whereSet := make(map[string]bool, len(whereCols))
	for _, c := range whereCols {
		c = strings.TrimSpace(c)
		if c != "" {
			whereSet[c] = true
		}
	}

	headers := rows[0]
	data := rows[1:]
	results := make([]string, 0, len(data))

	for _, row := range data {
		var setParts, whereParts []string

		for j, cell := range row {
			header := ""
			if j < len(headers) {
				header = strings.TrimSpace(headers[j])
			}

			var part string
			if cell == "NULL" {
				part = "`" + header + "` = NULL"
			} else {
				part = "`" + header + "` = '" + escapeSQL(cell) + "'"
			}

			if whereSet[header] {
				whereParts = append(whereParts, part)
			} else {
				setParts = append(setParts, part)
			}
		}

		if len(whereParts) > 0 && len(setParts) > 0 {
			sql := "UPDATE `" + table + "` SET " + strings.Join(setParts, ", ") + " WHERE " + strings.Join(whereParts, " AND ") + ";"
			results = append(results, sql)
		}
	}

	return results
}

// ReplaceNULLWithEmpty 将 "NULL" 替换为空字符串
func ReplaceNULLWithEmpty(rows [][]string) [][]string {
	result := make([][]string, len(rows))
	for i, row := range rows {
		newRow := make([]string, len(row))
		for j, cell := range row {
			if cell == "NULL" {
				newRow[j] = ""
			} else {
				newRow[j] = cell
			}
		}
		result[i] = newRow
	}
	return result
}
