package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	SpeedrunIGTDir string `json:"speedrunigt_dir"`

	AtumConfig string `json:"atum_config"`

	SetSpawnConfig string `json:"setspawn_config"`

	ZhNamesFile string `json:"zh_names_file"`

	OutputDir string `json:"output_dir"`

	TimeMode string `json:"time_mode"`

	PollIntervalMs int `json:"poll_interval_ms"`

	ClearOnReset bool `json:"clear_on_reset"`

	EmptyPlaceholder string `json:"empty_placeholder"`

	ShowRawSeedFallback bool `json:"show_raw_seed_fallback"`

	WebEnabled bool `json:"web_enabled"`
	WebPort    int  `json:"web_port"`
}

func DefaultConfig() *Config {
	home, _ := os.UserHomeDir()
	cfg := &Config{
		SpeedrunIGTDir:      filepath.Join(home, "speedrunigt"),
		AtumConfig:          "",
		SetSpawnConfig:      "",
		ZhNamesFile:         "",
		OutputDir:           "seedpace",
		TimeMode:            "igt",
		PollIntervalMs:      100,
		ClearOnReset:        true,
		EmptyPlaceholder:    "",
		ShowRawSeedFallback: true,
		WebEnabled:          true,
		WebPort:             8787,
	}
	return cfg
}

func LoadConfig(configPath string) (*Config, error) {
	cfg := DefaultConfig()
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf(msgConfigReadFail, err)
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf(msgConfigParseFail, err)
	}
	if cfg.PollIntervalMs <= 0 {
		cfg.PollIntervalMs = 100
	}
	if cfg.TimeMode != "igt" && cfg.TimeMode != "rta" {
		return nil, fmt.Errorf(msgTimeModeInvalid, cfg.TimeMode)
	}
	return cfg, nil
}

func (c *Config) latestWorldFile() string {
	return filepath.Join(c.SpeedrunIGTDir, "latest_world.json")
}

func (c *Config) zhNamesFileResolved() string {
	if c.ZhNamesFile != "" {
		return c.ZhNamesFile
	}
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	return filepath.Join(dir, "seed_names_zh.json")
}

func (c *Config) outputDirResolved() string {
	if filepath.IsAbs(c.OutputDir) {
		return c.OutputDir
	}
	exe, _ := os.Executable()
	return filepath.Join(filepath.Dir(exe), c.OutputDir)
}

func findDotMinecraft(worldPath string) string {
	dir := filepath.Clean(worldPath)
	for {
		if filepath.Base(dir) == ".minecraft" {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir || parent == "." {
			return ""
		}
		dir = parent
	}
}

func (c *Config) atumConfigResolved(worldPath string) string {
	if c.AtumConfig != "" {
		return c.AtumConfig
	}
	mc := findDotMinecraft(worldPath)
	if mc == "" {
		return ""
	}
	return filepath.Join(mc, "config", "mcsr", "atum.json")
}

func (c *Config) setSpawnConfigResolved(worldPath string) string {
	if c.SetSpawnConfig != "" {
		return c.SetSpawnConfig
	}
	mc := findDotMinecraft(worldPath)
	if mc == "" {
		return ""
	}
	return filepath.Join(mc, "config", "setspawn.json")
}
