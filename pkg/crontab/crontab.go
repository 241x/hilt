package crontab

import (
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/gorhill/cronexpr"
)

// TimeUnit 时间单位
type TimeUnit int

const (
	UnitMinute TimeUnit = iota
	UnitHour
	UnitDay
)

// Line 行
type Line struct {
	Exp  string
	Cmd  string
	Stat []int
}

// Result 结果
type Result struct {
	Head []string
	Rows []Line
}

var (
	// ErrInvalidContent 无效的 crontab 内容
	ErrInvalidContent = errors.New("invalid crontab content")
	// ErrInvalidExpr 无效的 crontab 表达式
	ErrInvalidExpr = errors.New("invalid crontab expression")
)

// Parse 解析 crontab 内容
func Parse(text string) ([]Line, error) {
	lines := strings.Split(text, "\n")
	result := make([]Line, 0)

	for _, item := range lines {
		item = strings.TrimSpace(item)
		item = strings.ReplaceAll(item, "\t", " ")

		if item == "" {
			continue
		}
		if item[0] == '#' {
			continue
		}
		if pos := strings.IndexByte(item, '#'); pos != -1 {
			item = strings.TrimSpace(item[:pos])
		}

		words := strings.Split(item, " ")
		if len(words) < 6 {
			return nil, ErrInvalidContent
		}

		result = append(result, Line{
			Exp: strings.Join(words[:5], " "),
			Cmd: strings.Join(words[5:], " "),
		})
	}

	return result, nil
}

// Analyze 分析 crontab 表达式
func Analyze(lines []Line, startTime, endTime time.Time, unit TimeUnit) (*Result, error) {
	if len(lines) == 0 {
		return nil, ErrInvalidContent
	}

	format, step := unitConfig(unit)

	st, _ := time.ParseInLocation(format, startTime.Format(format), time.Local)
	et, _ := time.ParseInLocation(format, endTime.Format(format), time.Local)

	head := make([]string, 0)
	for t := st; t.Before(et) || t.Equal(et); t = t.Add(step) {
		head = append(head, t.Format(format))
	}

	for i := range lines {
		expr, err := cronexpr.Parse(lines[i].Exp)
		if err != nil {
			return nil, ErrInvalidExpr
		}

		stat := make(map[string]int)
		cur := startTime.Add(-1 * time.Second)

		for {
			next := expr.Next(cur)
			if endTime.Before(next) {
				break
			}
			cur = next
			stat[cur.Format(format)]++
		}

		lines[i].Stat = make([]int, len(head))
		for j, h := range head {
			lines[i].Stat[j] = stat[h]
		}
	}

	sort.Sort(lineSort(lines))

	return &Result{Head: head, Rows: lines}, nil
}

// unitConfig 时间单位配置
func unitConfig(unit TimeUnit) (format string, step time.Duration) {
	switch unit {
	case UnitDay:
		return "2006-01-02", 24 * time.Hour
	case UnitHour:
		return "2006-01-02 15", time.Hour
	default:
		return "2006-01-02 15:04", time.Minute
	}
}

// lineSort 行排序
type lineSort []Line

// Len 获取行数
func (c lineSort) Len() int { return len(c) }

// Swap 交换行
func (c lineSort) Swap(i, j int) { c[i], c[j] = c[j], c[i] }

// Less 比较行
func (c lineSort) Less(i, j int) bool {
	for k := range c[i].Stat {
		if c[i].Stat[k] < c[j].Stat[k] {
			return true
		}
		if c[i].Stat[k] > c[j].Stat[k] {
			return false
		}
	}
	if c[i].Exp < c[j].Exp {
		return true
	}
	if c[i].Exp > c[j].Exp {
		return false
	}
	return c[i].Cmd < c[j].Cmd
}
