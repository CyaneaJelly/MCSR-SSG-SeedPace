package main

import "fmt"

// FormatTime 把毫秒格式化为速通标准时间串：M:SS.mmm（分钟不补零，秒补零到两位，毫秒补零到三位）。
// 超过 1 小时时使用 H:MM:SS.mmm。负值按 0 处理。
//
// 示例：
//
//	0        -> "0:00.000"
//	21477    -> "0:21.477"
//	83456    -> "1:23.456"
//	3661000  -> "1:01:01.000"
func FormatTime(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	millis := ms % 1000
	totalSec := ms / 1000
	sec := totalSec % 60
	min := (totalSec / 60) % 60
	hour := totalSec / 3600

	if hour > 0 {
		return fmt.Sprintf("%d:%02d:%02d.%03d", hour, min, sec, millis)
	}
	return fmt.Sprintf("%d:%02d.%03d", min, sec, millis)
}
