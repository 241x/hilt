package codebuf

import "testing"

func TestBuilder_Add(t *testing.T) {
	b := New()
	b.Add(0, "package main")
	b.Add(0, "")
	b.Add(1, "fmt.Println(\"hello\")")
	b.Add(0, "}")

	got := b.String()
	want := "package main\n\n    fmt.Println(\"hello\")\n}\n"

	if got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestBuilder_Edit(t *testing.T) {
	b := New()
	b.Add(0, "old code")
	ok := b.Edit(1, 2, "new code")
	if !ok {
		t.Fatal("Edit should succeed")
	}

	got := b.String()
	want := "        new code\n"
	if got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestBuilder_EditOutOfRange(t *testing.T) {
	b := New()
	b.Add(0, "line")

	if b.Edit(0, 0, "x") {
		t.Error("Edit(0) should fail (line numbers are 1-based)")
	}
	if b.Edit(2, 0, "x") {
		t.Error("Edit(2) should fail")
	}
}

func TestBuilder_CustomIndent(t *testing.T) {
	b := New()
	b.SetIndent("\t", 1)
	b.Add(0, "a")
	b.Add(1, "b")
	b.Add(2, "c")

	got := b.String()
	want := "a\n\tb\n\t\tc\n"
	if got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestBuilder_LineCount(t *testing.T) {
	b := New()
	if b.LineCount() != 0 {
		t.Error("empty builder should have 0 lines")
	}
	b.Add(0, "a")
	b.Add(0, "b")
	if b.LineCount() != 2 {
		t.Errorf("LineCount() = %d, want 2", b.LineCount())
	}
}

func TestBuilder_GenerateGormStruct(t *testing.T) {
	b := New()
	b.AddLine("type User struct {")
	b.AddIndentedLine(1, "ID   uint32 `json:\"id\" gorm:\"primaryKey\"`")
	b.AddIndentedLine(1, "Name string `json:\"name\" gorm:\"type:varchar;size:128\"`")
	b.AddLine("}")

	got := b.String()
	want := "type User struct {\n    ID   uint32 `json:\"id\" gorm:\"primaryKey\"`\n    Name string `json:\"name\" gorm:\"type:varchar;size:128\"`\n}\n"
	if got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestBuilder_Empty(t *testing.T) {
	b := New()
	if b.String() != "" {
		t.Errorf("empty builder = %q, want empty", b.String())
	}
}
