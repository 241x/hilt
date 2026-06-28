package tableparser

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantHeaders  []string
		wantRowCount int
		wantRows     [][]string
	}{
		{
			name: "standard_table",
			input: `+------+-----+
| name | age |
+------+-----+
| John | 30  |
| Jane | 25  |
+------+-----+`,
			wantHeaders:  []string{"name", "age"},
			wantRowCount: 2,
			wantRows:     [][]string{{"John", "30"}, {"Jane", "25"}},
		},
		{
			name: "no_separator_lines",
			input: `| name | age |
| John | 30  |`,
			wantHeaders:  []string{"name", "age"},
			wantRowCount: 1,
			wantRows:     [][]string{{"John", "30"}},
		},
		{
			name: "with_garbage_prefix",
			input: `some text
+----+-----+
| id | name |
+----+-----+
| 1  | foo  |
+----+-----+`,
			wantHeaders:  []string{},
			wantRowCount: 2,
			wantRows:     [][]string{{"id", "name"}, {"1", "foo"}},
		},
		{
			name:         "empty_input",
			input:        "",
			wantHeaders:  []string{},
			wantRowCount: 0,
			wantRows:     [][]string{},
		},
		{
			name: "single_column",
			input: `+----+
| id |
+----+
| 1  |
| 2  |
+----+`,
			wantHeaders:  []string{"id"},
			wantRowCount: 2,
			wantRows:     [][]string{{"1"}, {"2"}},
		},
		{
			name: "cells_with_empty_values",
			input: `+------+-----+------+
| name | age | city |
+------+-----+------+
| John |     | NY   |
|      | 25  |      |
+------+-----+------+`,
			wantHeaders:  []string{"name", "age", "city"},
			wantRowCount: 2,
			wantRows:     [][]string{{"John", "", "NY"}, {"", "25", ""}},
		},
		{
			name: "dashes_only",
			input: `---------
| a | b |
---------
| 1 | 2 |
---------`,
			wantHeaders:  []string{"a", "b"},
			wantRowCount: 1,
			wantRows:     [][]string{{"1", "2"}},
		},
		{
			name: "mix_plus_dash",
			input: `+--+---+
| a | b |
+--+---+
| 1 | 2 |
+--+---+`,
			wantHeaders:  []string{"a", "b"},
			wantRowCount: 1,
			wantRows:     [][]string{{"1", "2"}},
		},
		{
			name: "line_without_pipes",
			input: `plain text line
| a | b |
+--+---+
| 1 | 2 |`,
			wantHeaders:  []string{},
			wantRowCount: 2,
			wantRows:     [][]string{{"a", "b"}, {"1", "2"}},
		},
		{
			name: "empty_line_between_rows",
			input: `| a | b |

| 1 | 2 |`,
			wantHeaders:  []string{"a", "b"},
			wantRowCount: 2,
			wantRows:     [][]string{{}, {"1", "2"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)

			if tt.wantHeaders == nil {
				if result.Headers != nil {
					t.Errorf("Parse() headers = %v, want nil", result.Headers)
				}
				return
			}

			if !reflect.DeepEqual(result.Headers, tt.wantHeaders) {
				t.Errorf("Parse() headers = %v, want %v", result.Headers, tt.wantHeaders)
			}
			if result.RowCount() != tt.wantRowCount {
				t.Errorf("Parse() rowCount = %d, want %d", result.RowCount(), tt.wantRowCount)
			}
			if !reflect.DeepEqual(result.Rows, tt.wantRows) {
				t.Errorf("Parse() rows = %v, want %v", result.Rows, tt.wantRows)
			}
		})
	}
}

func TestTable_ColumnCount(t *testing.T) {
	tbl := Parse("+---+---+---+\n| a | b | c |\n+---+---+---+\n| 1 | 2 | 3 |\n+---+---+---+")
	if tbl.ColumnCount() != 3 {
		t.Errorf("ColumnCount() = %d, want 3", tbl.ColumnCount())
	}
}

func TestTable_RowCount(t *testing.T) {
	tbl := Parse("+---+\n| a |\n+---+\n| 1 |\n| 2 |\n+---+")
	if tbl.RowCount() != 2 {
		t.Errorf("RowCount() = %d, want 2", tbl.RowCount())
	}
}

func TestTable_AllRows(t *testing.T) {
	tbl := Parse("+---+---+\n| a | b |\n+---+---+\n| 1 | 2 |\n+---+---+")
	all := tbl.AllRows()
	if len(all) != 2 {
		t.Errorf("AllRows() len = %d, want 2", len(all))
	}
}

func TestTable_GetCell(t *testing.T) {
	tbl := Parse("+---+---+\n| a | b |\n+---+---+\n| 1 | 2 |\n+---+---+")

	if got := tbl.GetCell(0, 0); got != "a" {
		t.Errorf("GetCell(0,0) = %q, want %q", got, "a")
	}
	if got := tbl.GetCell(1, 1); got != "2" {
		t.Errorf("GetCell(1,1) = %q, want %q", got, "2")
	}
	if got := tbl.GetCell(-1, 0); got != "" {
		t.Errorf("GetCell(-1,0) = %q, want empty", got)
	}
	if got := tbl.GetCell(99, 99); got != "" {
		t.Errorf("GetCell(99,99) = %q, want empty", got)
	}
}

func TestParse_ExactPHPBehavior(t *testing.T) {
	result := Parse("some text\n+--+--+\n| a | b |\n+--+--+\n| 1 | 2 |\n+--+--+")

	if len(result.Headers) != 0 {
		t.Errorf("garbage line should produce empty header, got %v", result.Headers)
	}
	if result.RowCount() != 2 {
		t.Errorf("RowCount() = %d, want 2", result.RowCount())
	}
	if len(result.Rows) != 2 {
		t.Fatalf("len(Rows) = %d, want 2", len(result.Rows))
	}
	if !reflect.DeepEqual(result.Rows[0], []string{"a", "b"}) {
		t.Errorf("Rows[0] = %v, want [a b]", result.Rows[0])
	}
	if !reflect.DeepEqual(result.Rows[1], []string{"1", "2"}) {
		t.Errorf("Rows[1] = %v, want [1 2]", result.Rows[1])
	}
}

func TestTrimBeforeMarker(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "strips_garbage_before_table",
			input: "some text\n+--+--+\n| a | b |\n+--+--+",
			want:  "+--+--+\n| a | b |\n+--+--+",
		},
		{
			name:  "no_marker_returns_original",
			input: "just some text\nwithout marker",
			want:  "just some text\nwithout marker",
		},
		{
			name:  "marker_at_start",
			input: "+--+--+\n| a | b |",
			want:  "+--+--+\n| a | b |",
		},
		{
			name:  "empty_string",
			input: "",
			want:  "",
		},
		{
			name:  "marker_without_prefix",
			input: "+------+-----+\n| name | age |",
			want:  "+------+-----+\n| name | age |",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TrimBeforeMarker(tt.input)
			if got != tt.want {
				t.Errorf("TrimBeforeMarker(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseWithTrim(t *testing.T) {
	input := `SELECT * FROM users;
+------+-----+
| name | age |
+------+-----+
| John | 30  |
| Jane | 25  |
+------+-----+`

	cleaned := TrimBeforeMarker(input)
	result := Parse(cleaned)

	if len(result.Headers) != 2 {
		t.Errorf("Headers = %v, want [name age]", result.Headers)
	}
	if result.RowCount() != 2 {
		t.Errorf("RowCount() = %d, want 2", result.RowCount())
	}
}
