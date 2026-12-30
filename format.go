package main

import "fmt"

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
