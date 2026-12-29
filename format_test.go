package main

import "testing"

func TestFormatTime(t *testing.T) {
	cases := []struct {
		ms   int64
		want string
	}{
		{0, "0:00.000"},
		{-5, "0:00.000"},
		{999, "0:00.999"},
		{1000, "0:01.000"},
		{21477, "0:21.477"},
		{83456, "1:23.456"},
		{60000, "1:00.000"},
		{3599999, "59:59.999"},
		{3600000, "1:00:00.000"},
		{3661000, "1:01:01.000"},
	}
	for _, c := range cases {
		if got := FormatTime(c.ms); got != c.want {
			t.Errorf("FormatTime(%d) = %q, want %q", c.ms, got, c.want)
		}
	}
}
