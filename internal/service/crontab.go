package service

import (
	"time"

	"github.com/241x/hilt/pkg/crontab"
)

func CrontabAnalyze(text string, startTime, endTime time.Time, unit crontab.TimeUnit) (*crontab.Result, error) {
	lines, err := crontab.Parse(text)
	if err != nil {
		return nil, err
	}
	return crontab.Analyze(lines, startTime, endTime, unit)
}
