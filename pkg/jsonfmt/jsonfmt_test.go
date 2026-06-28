package jsonfmt

import (
	"strings"
	"testing"
)

func TestExtractJSON(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"pure_json", `{"a":1}`, `{"a":1}`},
		{"with_prefix", `some text {"a":1}`, `{"a":1}`},
		{"no_brace", `no json here`, `no json here`},
		{"nested", `data: {"a":{"b":2}} extra`, `{"a":{"b":2}} extra`},
		{"empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractJSON(tt.input)
			if got != tt.want {
				t.Errorf("ExtractJSON(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestPrettyPrint(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "simple_object",
			input: `{"b":2,"a":1}`,
			want: `{
  "a": 1,
  "b": 2
}`,
		},
		{
			name:    "invalid_json",
			input:   `{invalid`,
			wantErr: true,
		},
		{
			name:  "empty_object",
			input: `{}`,
			want:  `{}`,
		},
		{
			name:  "nested",
			input: `{"a":{"b":2}}`,
			want: `{
  "a": {
    "b": 2
  }
}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PrettyPrint(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("PrettyPrint(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("PrettyPrint(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestPrettyPrintRoundTrip(t *testing.T) {
	original := `{"name":"test","val":123}`
	pretty, err := PrettyPrint(original)
	if err != nil {
		t.Fatal(err)
	}

	minified, err := Minify(pretty)
	if err != nil {
		t.Fatal(err)
	}

	if minified != original {
		t.Errorf("RoundTrip: %q != %q", minified, original)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{`{"a":1}`, true},
		{`{}`, true},
		{`[]`, true},
		{`"string"`, true},
		{`123`, true},
		{`{broken`, false},
		{``, false},
		{`not json`, false},
	}

	for _, tt := range tests {
		got := Validate(tt.input)
		if got != tt.valid {
			t.Errorf("Validate(%q) = %v, want %v", tt.input, got, tt.valid)
		}
	}
}

func TestMinify(t *testing.T) {
	input := `{
  "a": 1,
  "b": 2
}`
	want := `{"a":1,"b":2}`

	got, err := Minify(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("Minify() = %q, want %q", got, want)
	}
}

func TestCompact(t *testing.T) {
	input := `{"a": 1,  "b":  2}`
	want := `{"a":1,"b":2}`

	got, err := Compact(input)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("Compact() = %q, want %q", got, want)
	}
}

func TestPrettyPrintBytes(t *testing.T) {
	input := []byte(`{"b":2}`)
	result, err := PrettyPrintBytes(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) == 0 {
		t.Error("PrettyPrintBytes returned empty result")
	}
}

func TestPrettyPrintNoHTMLEscape(t *testing.T) {
	input := `{"html":"<div>&</div>"}`
	result, err := PrettyPrint(input)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, "<div>") {
		t.Errorf("PrettyPrint escaped HTML: got %q", result)
	}
	if !strings.Contains(result, "&") {
		t.Errorf("PrettyPrint escaped ampersand: got %q", result)
	}
}

func TestMinifyNoHTMLEscape(t *testing.T) {
	input := `{"html":"<div>&</div>"}`
	result, err := Minify(input)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, "<div>") {
		t.Errorf("Minify escaped HTML: got %q", result)
	}
}

func TestExtractAndPrettyPrint(t *testing.T) {
	input := `some garbage prefix {"name":"test","val":123}`
	extracted := ExtractJSON(input)
	result, err := PrettyPrint(extracted)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, `"name"`) {
		t.Errorf("Expected output to contain name field: %q", result)
	}
}

func TestPrettyPrintEmptyObject(t *testing.T) {
	result, err := PrettyPrint(`{}`)
	if err != nil {
		t.Fatal(err)
	}
	if result != "{}" {
		t.Errorf("PrettyPrint({}) = %q, want %q", result, "{}")
	}
}

func TestEscape(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"hello", "hello"},
		{`say "hello"`, `say \"hello\"`},
		{"line1\nline2", `line1\nline2`},
		{"tab\there", `tab\there`},
		{`back\slash`, `back\\slash`},
		{"", ""},
		{"汉字", "汉字"},
		{"a/b", "a/b"},
	}

	for _, tt := range tests {
		got := Escape(tt.input)
		if got != tt.want {
			t.Errorf("Escape(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestUnescape(t *testing.T) {
	tests := []struct {
		input   string
		want    string
		wantErr bool
	}{
		{"hello", "hello", false},
		{`say \"hello\"`, `say "hello"`, false},
		{`line1\nline2`, "line1\nline2", false},
		{`tab\there`, "tab\there", false},
		{`back\\slash`, `back\slash`, false},
		{"", "", false},
		{`汉字`, "汉字", false},
		{`a\/b`, "a/b", false},
		{`\u0048\u0065\u006c\u006c\u006f`, "Hello", false},
		{`bad\escape`, "", true},
		{`\x00`, "", true},
	}

	for _, tt := range tests {
		got, err := Unescape(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("Unescape(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			continue
		}
		if !tt.wantErr && got != tt.want {
			t.Errorf("Unescape(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestEscapeRoundTrip(t *testing.T) {
	originals := []string{
		`hello "world"`,
		"line1\nline2\there",
		`path/to/file`,
		"",
		"你好\n世界",
	}

	for _, original := range originals {
		escaped := Escape(original)
		unescaped, err := Unescape(escaped)
		if err != nil {
			t.Errorf("Unescape(Escape(%q)) error: %v", original, err)
			continue
		}
		if unescaped != original {
			t.Errorf("RoundTrip(%q): got %q", original, unescaped)
		}
	}
}

func TestEscape_NoPanic(t *testing.T) {
	inputs := []string{
		"",
		"\x00\x01\x02",
		"\xff\xfe\xfd",
		"a",
		strings.Repeat("hello \"world\"\n", 10000),
		"\x00null\x00byte",
	}
	for _, s := range inputs {
		got := Escape(s)
		_ = got
	}
}

func TestUnescape_NoPanic(t *testing.T) {
	inputs := []string{
		"",
		"hello",
		`\n\t\r`,
		`\"`,
		`\\`,
		strings.Repeat(`\"hello\"\n`, 10000),
		"\x00",
	}
	for _, s := range inputs {
		Unescape(s)
	}
}
