package service

import "github.com/241x/hilt/pkg/timestamp"

type TimestampResult struct {
	Unix      int64  `json:"unix"`
	Formatted string `json:"formatted"`
}

func TimestampNow() *TimestampResult {
	unix, formatted := timestamp.Now()
	return &TimestampResult{Unix: unix, Formatted: formatted}
}

func TimestampToFormatted(ts int64) string {
	return timestamp.ToFormatted(ts)
}

func TimestampToTimestamp(formatted string) (int64, error) {
	return timestamp.ToTimestamp(formatted)
}
