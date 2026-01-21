package datetime

import "time"

// NowUTC 返回当前 UTC 时间
func NowUTC() time.Time { return time.Now().UTC() }

// FormatYYYYMMDD 将时间格式化为 2006-01-02
func FormatYYYYMMDD(t time.Time) string { return t.Format("2006-01-02") }

// ParseYYYYMMDD 解析形如 2006-01-02 的日期字符串，时区使用本地
func ParseYYYYMMDD(s string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", s, time.Local)
}

// AddDays 在时间上增加 n 天
func AddDays(t time.Time, days int) time.Time { return t.AddDate(0, 0, days) }

// StartOfDay 返回当天 00:00:00（本地时区）
func StartOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	loc := t.Location()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// EndOfDay 返回当天 23:59:59.999999999（本地时区）
func EndOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	loc := t.Location()
	return time.Date(y, m, d, 23, 59, 59, int(time.Second-time.Nanosecond), loc)
}

// DaysBetween 返回两个日期相差的整天数（按 UTC 日期差计算）
func DaysBetween(a, b time.Time) int {
	aUTC := time.Date(a.UTC().Year(), a.UTC().Month(), a.UTC().Day(), 0, 0, 0, 0, time.UTC)
	bUTC := time.Date(b.UTC().Year(), b.UTC().Month(), b.UTC().Day(), 0, 0, 0, 0, time.UTC)
	d := bUTC.Sub(aUTC)
	if d < 0 {
		d = -d
	}
	return int(d.Hours() / 24)
}
