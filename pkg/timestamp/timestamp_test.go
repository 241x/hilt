package timestamp

import (
	"testing"
	"time"
)

func TestNow(t *testing.T) {
	unix, formatted := Now()
	now := time.Now()

	if unix <= 0 {
		t.Errorf("Now() unix = %d, want > 0", unix)
	}

	delta := now.Unix() - unix
	if delta < -1 || delta > 1 {
		t.Errorf("Now() unix = %d, now.Unix() = %d, delta too large: %d", unix, now.Unix(), delta)
	}

	expectedFormat := time.Unix(unix, 0).Format(TimeFormat)
	if formatted != expectedFormat {
		t.Errorf("Now() formatted = %q, want %q", formatted, expectedFormat)
	}
}

func TestToFormatted(t *testing.T) {
	tests := []struct {
		name string
		ts   int64
		want string
	}{
		{"epoch", 0, "1970-01-01 08:00:00"},
		{"known_date", 1609459200, "2021-01-01 08:00:00"},
		{"max_10_digit", 9999999999, "2286-11-21 01:46:39"},
		{"single_digit", 1, "1970-01-01 08:00:01"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToFormatted(tt.ts)
			if got != tt.want {
				t.Errorf("ToFormatted(%d) = %q, want %q", tt.ts, got, tt.want)
			}
		})
	}
}

func TestToTimestamp(t *testing.T) {
	tests := []struct {
		name      string
		formatted string
		want      int64
		wantErr   bool
	}{
		{"epoch", "1970-01-01 08:00:00", 0, false},
		{"known_date", "2021-01-01 08:00:00", 1609459200, false},
		{"bad_format", "2021/01/01 08:00:00", 0, true},
		{"empty_string", "", 0, true},
		{"garbage", "not a date", 0, true},
		{"missing_seconds", "2021-01-01 08:00", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ToTimestamp(tt.formatted)
			if (err != nil) != tt.wantErr {
				t.Errorf("ToTimestamp(%q) error = %v, wantErr %v", tt.formatted, err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("ToTimestamp(%q) = %d, want %d", tt.formatted, got, tt.want)
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	timestamps := []int64{0, 1, 1609459200, 1700000000, 9999999999}

	for _, ts := range timestamps {
		formatted := ToFormatted(ts)
		back, err := ToTimestamp(formatted)
		if err != nil {
			t.Errorf("ToTimestamp(ToFormatted(%d)) error: %v", ts, err)
			continue
		}
		if back != ts {
			t.Errorf("RoundTrip(%d): got %d", ts, back)
		}
	}
}

func TestToFormattedTimeFormat(t *testing.T) {
	ts := int64(1609459200)
	formatted := ToFormatted(ts)
	_, err := time.Parse(TimeFormat, formatted)
	if err != nil {
		t.Errorf("ToFormatted(%d) produced %q which does not match TimeFormat: %v", ts, formatted, err)
	}
}
