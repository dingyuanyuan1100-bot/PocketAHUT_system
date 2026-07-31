package constants

import "time"

// TimeFormatDateTime 标准日期时间格式（年-月-日 时:分:秒）
const TimeFormatDateTime = "2006-01-02 15:04:05"

// ParseLocalTime 解析本地时区日期时间字符串；空串或非法输入返回零值 time.Time。
// 语义与 time.ParseInLocation(TimeFormatDateTime, s, time.Local) 忽略错误的写法一致。
// 支持并发调用（无共享状态）。
func ParseLocalTime(s string) time.Time {
	t, _ := time.ParseInLocation(TimeFormatDateTime, s, time.Local)
	return t
}
