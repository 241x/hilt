package sqlgen

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestInsertStatements(t *testing.T) {
	tests := []struct {
		name    string
		table   string
		rows    [][]string
		want    []string
		wantNil bool
	}{
		{
			name:  "basic_insert",
			table: "users",
			rows: [][]string{
				{"name", "age"},
				{"John", "30"},
			},
			want: []string{
				"INSERT INTO `users` (`name`, `age`) VALUES ('John', '30');",
			},
		},
		{
			name:  "multiple_rows",
			table: "users",
			rows: [][]string{
				{"name", "age"},
				{"John", "30"},
				{"Jane", "25"},
			},
			want: []string{
				"INSERT INTO `users` (`name`, `age`) VALUES ('John', '30');",
				"INSERT INTO `users` (`name`, `age`) VALUES ('Jane', '25');",
			},
		},
		{
			name:  "skip_null_values",
			table: "users",
			rows: [][]string{
				{"name", "age", "city"},
				{"John", "NULL", "NY"},
			},
			want: []string{
				"INSERT INTO `users` (`name`, `city`) VALUES ('John', 'NY');",
			},
		},
		{
			name:  "all_null_row",
			table: "users",
			rows: [][]string{
				{"name", "age"},
				{"NULL", "NULL"},
			},
			want: []string{},
		},
		{
			name:  "escape_single_quote",
			table: "users",
			rows: [][]string{
				{"name"},
				{"O'Brien"},
			},
			want: []string{
				"INSERT INTO `users` (`name`) VALUES ('O\\'Brien');",
			},
		},
		{
			name:    "insufficient_rows",
			table:   "users",
			rows:    [][]string{{"name"}},
			wantNil: true,
		},
		{
			name:    "nil_rows",
			table:   "users",
			rows:    nil,
			wantNil: true,
		},
		{
			name:  "row_shorter_than_header",
			table: "users",
			rows: [][]string{
				{"a", "b", "c"},
				{"1"},
			},
			want: []string{
				"INSERT INTO `users` (`a`) VALUES ('1');",
			},
		},
		{
			name:  "row_longer_than_header",
			table: "users",
			rows: [][]string{
				{"a"},
				{"1", "2", "3"},
			},
			want: []string{
				"INSERT INTO `users` (`a`, ``, ``) VALUES ('1', '2', '3');",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := InsertStatements(tt.table, tt.rows)
			if tt.wantNil {
				if got != nil {
					t.Errorf("InsertStatements() = %v, want nil", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("InsertStatements() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUpdateStatements(t *testing.T) {
	tests := []struct {
		name      string
		table     string
		whereCols []string
		rows      [][]string
		want      []string
		wantNil   bool
	}{
		{
			name:      "basic_update",
			table:     "users",
			whereCols: []string{"id"},
			rows: [][]string{
				{"id", "name", "age"},
				{"1", "John", "30"},
			},
			want: []string{
				"UPDATE `users` SET `name` = 'John', `age` = '30' WHERE `id` = '1';",
			},
		},
		{
			name:      "multiple_where_cols",
			table:     "users",
			whereCols: []string{"id", "name"},
			rows: [][]string{
				{"id", "name", "age"},
				{"1", "John", "30"},
			},
			want: []string{
				"UPDATE `users` SET `age` = '30' WHERE `id` = '1' AND `name` = 'John';",
			},
		},
		{
			name:      "null_value_unquoted",
			table:     "users",
			whereCols: []string{"id"},
			rows: [][]string{
				{"id", "name", "age"},
				{"1", "NULL", "NULL"},
			},
			want: []string{
				"UPDATE `users` SET `name` = NULL, `age` = NULL WHERE `id` = '1';",
			},
		},
		{
			name:      "no_set_parts",
			table:     "users",
			whereCols: []string{"id", "name"},
			rows: [][]string{
				{"id", "name"},
				{"1", "John"},
			},
			want: []string{},
		},
		{
			name:      "no_where_parts",
			table:     "users",
			whereCols: []string{"nonexistent"},
			rows: [][]string{
				{"id", "name"},
				{"1", "John"},
			},
			want: []string{},
		},
		{
			name:    "insufficient_rows",
			table:   "users",
			rows:    [][]string{{"id"}},
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := UpdateStatements(tt.table, tt.whereCols, tt.rows)
			if tt.wantNil {
				if got != nil {
					t.Errorf("UpdateStatements() = %v, want nil", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("UpdateStatements() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReplaceNULLWithEmpty(t *testing.T) {
	input := [][]string{
		{"name", "age"},
		{"John", "NULL"},
		{"NULL", "25"},
	}
	want := [][]string{
		{"name", "age"},
		{"John", ""},
		{"", "25"},
	}

	got := ReplaceNULLWithEmpty(input)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReplaceNULLWithEmpty() = %v, want %v", got, want)
	}

	if len(input) != len(got) {
		t.Error("ReplaceNULLWithEmpty should not modify original length")
	}
}

func TestEscapeSQL(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"hello", "hello"},
		{"it's", "it\\'s"},
		{`back\slash`, `back\\slash`},
		{`quote"here`, `quote\"here`},
		{"null\x00byte", "null\\0byte"},
	}

	for _, tt := range tests {
		got := escapeSQL(tt.input)
		if got != tt.want {
			t.Errorf("escapeSQL(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestIntegrationInsertFromParsedTable(t *testing.T) {
	raw := `+------+-----+------+
| name | age | city |
+------+-----+------+
| John | 30  | NY   |
| Jane | NULL| LA   |
+------+-----+------+`

	rows := parseRawTable(raw)
	results := InsertStatements("people", rows)

	expected := []string{
		"INSERT INTO `people` (`name`, `age`, `city`) VALUES ('John', '30', 'NY');",
		"INSERT INTO `people` (`name`, `city`) VALUES ('Jane', 'LA');",
	}

	if !reflect.DeepEqual(results, expected) {
		t.Errorf("Integration insert:\n  got  %v\n  want %v", results, expected)
	}
}

func TestIntegrationUpdateFromParsedTable(t *testing.T) {
	raw := `+----+------+-----+
| id | name | age |
+----+------+-----+
| 1  | John | 30  |
| 2  | Jane | 25  |
+----+------+-----+`

	rows := parseRawTable(raw)
	results := UpdateStatements("users", []string{"id"}, rows)

	expected := []string{
		"UPDATE `users` SET `name` = 'John', `age` = '30' WHERE `id` = '1';",
		"UPDATE `users` SET `name` = 'Jane', `age` = '25' WHERE `id` = '2';",
	}

	if !reflect.DeepEqual(results, expected) {
		t.Errorf("Integration update:\n  got  %v\n  want %v", results, expected)
	}
}

func parseRawTable(text string) [][]string {
	lines := strings.Split(text, "\n")
	var data [][]string
	sepRe := regexp.MustCompile(`^[\+\-]+$`)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if sepRe.MatchString(line) {
			continue
		}
		cells := strings.Split(line, "|")
		n := len(cells)
		row := make([]string, 0)
		for i := 1; i < n-1; i++ {
			row = append(row, strings.TrimSpace(cells[i]))
		}
		data = append(data, row)
	}
	return data
}
