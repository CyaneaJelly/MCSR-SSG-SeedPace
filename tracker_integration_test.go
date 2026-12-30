package main

import (
	"os"
	"path/filepath"
	"testing"
)

func readFileOrFail(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取 %s 失败: %v", path, err)
	}
	return string(data)
}

func writeFileOrFail(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTrackerEndToEnd(t *testing.T) {
	tmp := t.TempDir()

	srigtDir := filepath.Join(tmp, "speedrunigt")
	latest := filepath.Join(srigtDir, "latest_world.json")
	outDir := filepath.Join(tmp, "output")

	instA := filepath.Join(tmp, "instances", "clock", ".minecraft")
	worldA := filepath.Join(instA, "saves", "Set Speedrun #1")
	writeFileOrFail(t, filepath.Join(instA, "config", "mcsr", "atum.json"), `{"seed":"2984198431426858954"}`)
	writeFileOrFail(t, filepath.Join(instA, "config", "setspawn.json"), `{"seeds":[{"seed":"2984198431426858954","seed_name":"clock"}]}`)
	writeFileOrFail(t, filepath.Join(worldA, "speedrunigt", "events.log"),
		"rsg.enter_nether 76665 21477\nrsg.enter_bastion 81670 26470\n")

	instB := filepath.Join(tmp, "instances", "other", ".minecraft")
	worldB := filepath.Join(instB, "saves", "Set Speedrun #2")
	writeFileOrFail(t, filepath.Join(instB, "config", "mcsr", "atum.json"), `{"seed":"-4530634556500121041"}`)
	writeFileOrFail(t, filepath.Join(instB, "config", "setspawn.json"), `{"seeds":[{"seed":"-4530634556500121041","seed_name":"dolphin"}]}`)
	writeFileOrFail(t, filepath.Join(worldB, "speedrunigt", "events.log"), "")

	cfg := DefaultConfig()
	cfg.SpeedrunIGTDir = srigtDir
	cfg.OutputDir = outDir
	cfg.TimeMode = "igt"

	names := NewSeedNames()
	names.zh["2984198431426858954"] = "时钟"
	names.zh["-4530634556500121041"] = "海豚种"

	tr := &Tracker{cfg: cfg, names: names, outDir: outDir}

	writeFileOrFail(t, latest, `{"world_path":"`+filepath.ToSlash(worldA)+`"}`)
	tr.update()

	if got := readFileOrFail(t, filepath.Join(outDir, "seed.txt")); got != "时钟" {
		t.Errorf("seed.txt = %q, want 时钟", got)
	}
	if got := readFileOrFail(t, filepath.Join(outDir, "enter_nether.txt")); got != "0:21.477" {
		t.Errorf("enter_nether.txt = %q, want 0:21.477", got)
	}
	if got := readFileOrFail(t, filepath.Join(outDir, "enter_bastion.txt")); got != "0:26.470" {
		t.Errorf("enter_bastion.txt = %q, want 0:26.470", got)
	}

	writeFileOrFail(t, latest, `{"world_path":"`+filepath.ToSlash(worldB)+`"}`)
	tr.update()

	if got := readFileOrFail(t, filepath.Join(outDir, "enter_nether.txt")); got != "" {
		t.Errorf("reset 后 enter_nether.txt = %q, want 空", got)
	}
	if got := readFileOrFail(t, filepath.Join(outDir, "seed.txt")); got != "海豚种" {
		t.Errorf("换实例后 seed.txt = %q, want 海豚种", got)
	}
}

func TestFindDotMinecraft(t *testing.T) {
	cases := []struct {
		worldPath string
		want      string
	}{
		{
			`D:/PrismLauncher/instances/clock/.minecraft/saves/Set Speedrun #1`,
			filepath.Clean(`D:/PrismLauncher/instances/clock/.minecraft`),
		},
		{
			`C:\Users\me\MultiMC\instances\foo\.minecraft\saves\World`,
			filepath.Clean(`C:\Users\me\MultiMC\instances\foo\.minecraft`),
		},
		{`/no/minecraft/here/world`, ""},
	}
	for _, c := range cases {
		if got := findDotMinecraft(c.worldPath); got != c.want {
			t.Errorf("findDotMinecraft(%q) = %q, want %q", c.worldPath, got, c.want)
		}
	}
}
