package main

import "testing"

func TestParseEventLine(t *testing.T) {
	cases := []struct {
		line   string
		wantID string
		wantRTA int64
		wantIGT int64
		ok     bool
	}{
		// 真实样本：事件名 RTA IGT（毫秒）
		{"rsg.enter_nether 76665 21477", "rsg.enter_nether", 76665, 21477, true},
		{"rsg.enter_bastion 81670 26470", "rsg.enter_bastion", 81670, 26470, true},
		{"common.view_seed 0 0", "common.view_seed", 0, 0, true},
		{"rsg.credits 123456 100000 1", "rsg.credits", 123456, 100000, true}, // 带可选版本号
		// 非法行
		{"", "", 0, 0, false},
		{"只有事件名", "", 0, 0, false},
		{"rsg.x abc 123", "", 0, 0, false},
		{"rsg.x 1", "", 0, 0, false},
	}

	for _, c := range cases {
		ev, ok := parseEventLine(c.line)
		if ok != c.ok {
			t.Errorf("parseEventLine(%q) ok=%v, want %v", c.line, ok, c.ok)
			continue
		}
		if !ok {
			continue
		}
		if ev.id != c.wantID || ev.rta != c.wantRTA || ev.igt != c.wantIGT {
			t.Errorf("parseEventLine(%q) = {%s %d %d}, want {%s %d %d}",
				c.line, ev.id, ev.rta, ev.igt, c.wantID, c.wantRTA, c.wantIGT)
		}
	}
}

// TestStagesCoverage 确保五个阶段事件 ID 与预期一致，避免误改导致漏采。
func TestStagesCoverage(t *testing.T) {
	want := []string{
		"rsg.enter_nether",
		"rsg.enter_bastion",
		"rsg.enter_stronghold",
		"rsg.enter_end",
		"rsg.credits",
	}
	if len(stages) != len(want) {
		t.Fatalf("stages 数量 = %d, want %d", len(stages), len(want))
	}
	for i, st := range stages {
		if st.event != want[i] {
			t.Errorf("stages[%d].event = %q, want %q", i, st.event, want[i])
		}
		if st.file == "" {
			t.Errorf("stages[%d].file 为空", i)
		}
	}
}
