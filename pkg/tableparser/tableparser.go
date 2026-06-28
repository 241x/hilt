package tableparser

import (
	"regexp"
	"strings"
)

var sepLineRe = regexp.MustCompile(`^[\+\-]+$`)

// TrimBeforeMarker 去除字符串中在 "+-" 之前的内容
func TrimBeforeMarker(s string) string {
	pos := strings.Index(s, "+-")
	if pos == -1 {
		return s
	}
	return s[pos:]
}

// Table 数据表格
type Table struct {
	Headers []string
	Rows    [][]string
}

// Parse 解析数据表格
func Parse(text string) *Table {
	lines := strings.Split(text, "\n")
	rows := make([][]string, 0)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if sepLineRe.MatchString(line) {
			continue
		}

		cells := strings.Split(line, "|")
		n := len(cells)
		row := make([]string, 0)
		for i := 1; i < n-1; i++ {
			row = append(row, strings.TrimSpace(cells[i]))
		}

		rows = append(rows, row)
	}

	if len(rows) == 0 {
		return &Table{}
	}

	return &Table{
		Headers: rows[0],
		Rows:    rows[1:],
	}
}

// ColumnCount 获取数据表格的列数
func (t *Table) ColumnCount() int {
	if len(t.Headers) == 0 && len(t.Rows) > 0 {
		return len(t.Rows[0])
	}
	return len(t.Headers)
}

// RowCount 获取数据表格的行数
func (t *Table) RowCount() int {
	return len(t.Rows)
}

// AllRows 获取所有行，包括表头
func (t *Table) AllRows() [][]string {
	all := make([][]string, 0, len(t.Rows)+1)
	all = append(all, t.Headers)
	all = append(all, t.Rows...)
	return all
}

// GetCell 获取指定行指定列的单元格内容
func (t *Table) GetCell(row, col int) string {
	if row < 0 || col < 0 {
		return ""
	}

	r := t.AllRows()
	if row >= len(r) || col >= len(r[row]) {
		return ""
	}
	return r[row][col]
}
