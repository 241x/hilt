package crontab

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	text := `*/1 * * * * /usr/bin/php /home/test.php
0 2 * * * /usr/bin/backup.sh`

	lines, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("len(lines) = %d, want 2", len(lines))
	}
	if lines[0].Exp != "*/1 * * * *" {
		t.Errorf("line[0].Exp = %q", lines[0].Exp)
	}
	if lines[0].Cmd != "/usr/bin/php /home/test.php" {
		t.Errorf("line[0].Cmd = %q", lines[0].Cmd)
	}
	if lines[1].Exp != "0 2 * * *" {
		t.Errorf("line[1].Exp = %q", lines[1].Exp)
	}
}

func TestParse_SkipComments(t *testing.T) {
	text := `# This is a comment
*/1 * * * * /usr/bin/php /home/test.php
# Another comment`

	lines, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("len(lines) = %d, want 1", len(lines))
	}
}

func TestParse_InlineComments(t *testing.T) {
	text := `*/1 * * * * /usr/bin/php /home/test.php # run every minute`

	lines, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("len(lines) = %d, want 1", len(lines))
	}
	if strings.Contains(lines[0].Cmd, "#") {
		t.Errorf("inline comment not stripped: %q", lines[0].Cmd)
	}
}

func TestParse_Tabs(t *testing.T) {
	text := "*/1\t*\t*\t*\t*\t/usr/bin/php\t/home/test.php"

	lines, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("len(lines) = %d, want 1", len(lines))
	}
	if lines[0].Exp != "*/1 * * * *" {
		t.Errorf("tabs not normalized: %q", lines[0].Exp)
	}
}

func TestParse_TooFewFields(t *testing.T) {
	text := `* * * * /usr/bin/php`

	_, err := Parse(text)
	if err != ErrInvalidContent {
		t.Errorf("expected ErrInvalidContent, got %v", err)
	}
}

func TestParse_Empty(t *testing.T) {
	lines, err := Parse("")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 0 {
		t.Errorf("len(lines) = %d, want 0", len(lines))
	}

	lines, err = Parse("# only comments\n# nothing here")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 0 {
		t.Errorf("len(lines) = %d, want 0", len(lines))
	}
}

func TestParse_EmptyLines(t *testing.T) {
	text := "\n\n*/1 * * * * /usr/bin/php /home/test.php\n\n"

	lines, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("len(lines) = %d, want 1", len(lines))
	}
}

func TestParse_LeadingWhitespace(t *testing.T) {
	text := "  */1 * * * * /usr/bin/php /home/test.php  "

	lines, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("len(lines) = %d, want 1", len(lines))
	}
}

func TestAnalyze_EveryMinute(t *testing.T) {
	text := `*/1 * * * * /usr/bin/php /home/test.php`
	lines, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}

	start := time.Date(2024, 1, 1, 8, 0, 0, 0, time.Local)
	end := time.Date(2024, 1, 1, 8, 2, 0, 0, time.Local)

	result, err := Analyze(lines, start, end, UnitMinute)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Head) != 3 {
		t.Fatalf("len(Head) = %d, want 3", len(result.Head))
	}
	for i, expected := range []string{"2024-01-01 08:00", "2024-01-01 08:01", "2024-01-01 08:02"} {
		if result.Head[i] != expected {
			t.Errorf("Head[%d] = %q, want %q", i, result.Head[i], expected)
		}
	}

	if len(result.Rows) != 1 {
		t.Fatalf("len(Rows) = %d, want 1", len(result.Rows))
	}

	expectedStat := []int{1, 1, 1}
	if !reflect.DeepEqual(result.Rows[0].Stat, expectedStat) {
		t.Errorf("Stat = %v, want %v", result.Rows[0].Stat, expectedStat)
	}
}

func TestAnalyze_SpecificTimes(t *testing.T) {
	text := `0 8 * * * /usr/bin/morning.sh
30 8 * * * /usr/bin/late_morning.sh`

	lines, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}

	start := time.Date(2024, 1, 1, 8, 0, 0, 0, time.Local)
	end := time.Date(2024, 1, 1, 8, 30, 0, 0, time.Local)

	result, err := Analyze(lines, start, end, UnitMinute)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Rows) != 2 {
		t.Fatalf("len(Rows) = %d, want 2", len(result.Rows))
	}

	row0 := findRow(result.Rows, "/usr/bin/morning.sh")
	row1 := findRow(result.Rows, "/usr/bin/late_morning.sh")

	if row0 == nil || row1 == nil {
		t.Fatal("rows not found")
	}

	idx0 := indexOf(result.Head, "2024-01-01 08:00")
	idx30 := indexOf(result.Head, "2024-01-01 08:30")

	if row0.Stat[idx0] != 1 {
		t.Errorf("morning at 08:00 = %d, want 1", row0.Stat[idx0])
	}
	if row1.Stat[idx30] != 1 {
		t.Errorf("late_morning at 08:30 = %d, want 1", row1.Stat[idx30])
	}
}

func TestAnalyze_HourGranularity(t *testing.T) {
	text := `*/15 * * * * /usr/bin/quarterly.sh`
	lines, _ := Parse(text)

	start := time.Date(2024, 1, 1, 8, 0, 0, 0, time.Local)
	end := time.Date(2024, 1, 1, 10, 0, 0, 0, time.Local)

	result, err := Analyze(lines, start, end, UnitHour)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Head) != 3 {
		t.Fatalf("len(Head) = %d, want 3", len(result.Head))
	}

	row := result.Rows[0]
	for _, v := range row.Stat[:2] {
		if v != 4 {
			t.Errorf("quarterly in hour = %d, want 4", v)
		}
	}
	if row.Stat[2] != 1 {
		t.Errorf("last hour quarterly = %d, want 1 (10:00:00 inclusive)", row.Stat[2])
	}
}

func TestAnalyze_DayGranularity(t *testing.T) {
	text := `0 0 * * * /usr/bin/daily.sh`
	lines, _ := Parse(text)

	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.Local)
	end := time.Date(2024, 1, 3, 0, 0, 0, 0, time.Local)

	result, err := Analyze(lines, start, end, UnitDay)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Head) != 3 {
		t.Fatalf("len(Head) = %d, want 3", len(result.Head))
	}

	row := result.Rows[0]
	for _, v := range row.Stat {
		if v != 1 {
			t.Errorf("daily count = %d, want 1", v)
		}
	}
}

func TestAnalyze_SortOrder(t *testing.T) {
	text := `*/5 * * * * /usr/bin/often.sh
0 0 * * * /usr/bin/rarely.sh`

	lines, _ := Parse(text)

	start := time.Date(2024, 1, 1, 8, 0, 0, 0, time.Local)
	end := time.Date(2024, 1, 1, 9, 0, 0, 0, time.Local)

	result, err := Analyze(lines, start, end, UnitMinute)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Rows) != 2 {
		t.Fatalf("len(Rows) = %d, want 2", len(result.Rows))
	}

	sumFirst := sum(result.Rows[0].Stat)
	sumSecond := sum(result.Rows[1].Stat)
	if sumFirst >= sumSecond {
		t.Errorf("less frequent task should sort first (ascending): %d >= %d", sumFirst, sumSecond)
	}
}

func TestAnalyze_EventsAtStartTime(t *testing.T) {
	text := `0 8 * * * /usr/bin/exactly_start.sh`
	lines, _ := Parse(text)

	start := time.Date(2024, 1, 1, 8, 0, 0, 0, time.Local)
	end := time.Date(2024, 1, 1, 8, 0, 0, 0, time.Local)

	result, err := Analyze(lines, start, end, UnitMinute)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Rows) != 1 {
		t.Fatalf("len(Rows) = %d, want 1", len(result.Rows))
	}
	if result.Rows[0].Stat[0] != 1 {
		t.Errorf("event at start time not counted: %v", result.Rows[0].Stat)
	}
}

func TestAnalyze_InvalidExpression(t *testing.T) {
	lines := []Line{{Exp: "not a valid cron expr", Cmd: "/usr/bin/test"}}
	start := time.Now()
	end := start.Add(1 * time.Hour)

	_, err := Analyze(lines, start, end, UnitMinute)
	if err != ErrInvalidExpr {
		t.Errorf("expected ErrInvalidExpr, got %v", err)
	}
}

func TestAnalyze_EmptyLines(t *testing.T) {
	_, err := Analyze(nil, time.Now(), time.Now().Add(time.Hour), UnitMinute)
	if err != ErrInvalidContent {
		t.Errorf("expected ErrInvalidContent, got %v", err)
	}
}

func TestUnitConfig(t *testing.T) {
	f, s := unitConfig(UnitMinute)
	if f != "2006-01-02 15:04" || s != time.Minute {
		t.Errorf("minute: format=%q step=%v", f, s)
	}

	f, s = unitConfig(UnitHour)
	if f != "2006-01-02 15" || s != time.Hour {
		t.Errorf("hour: format=%q step=%v", f, s)
	}

	f, s = unitConfig(UnitDay)
	if f != "2006-01-02" || s != 24*time.Hour {
		t.Errorf("day: format=%q step=%v", f, s)
	}
}

func findRow(rows []Line, cmd string) *Line {
	for i := range rows {
		if rows[i].Cmd == cmd {
			return &rows[i]
		}
	}
	return nil
}

func indexOf(slice []string, s string) int {
	for i, v := range slice {
		if v == s {
			return i
		}
	}
	return -1
}

func sum(s []int) int {
	total := 0
	for _, v := range s {
		total += v
	}
	return total
}
