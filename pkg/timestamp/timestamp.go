package timestamp

import "time"

// TimeFormat 时间格式
const TimeFormat = "2006-01-02 15:04:05"

// Now 获取当前时间的 Unix 时间戳和格式化时间字符串
func Now() (int64, string) {
	now := time.Now()
	return now.Unix(), now.Format(TimeFormat)
}

// ToFormatted 将 Unix 时间戳转换为格式化时间字符串
func ToFormatted(ts int64) string {
	return time.Unix(ts, 0).Format(TimeFormat)
}

// ToTimestamp 将格式化时间字符串转换为 Unix 时间戳
func ToTimestamp(formatted string) (int64, error) {
	t, err := time.ParseInLocation(TimeFormat, formatted, time.Local)
	if err != nil {
		return 0, err
	}
	return t.Unix(), nil
}
