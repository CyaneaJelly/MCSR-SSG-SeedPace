package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config 描述程序运行所需的全部路径与行为参数。
// 默认值针对作者本机（Windows + PrismLauncher）场景，其他用户可通过
// 同目录下的 config.json 覆盖。
type Config struct {
	// SpeedrunIGT 全局目录，latest_world.json 位于此目录下。
	// 默认取用户主目录下的 speedrunigt 文件夹。
	SpeedrunIGTDir string `json:"speedrunigt_dir"`

	// Atum 配置文件路径，其 seed 字段表示当前使用的种子。
	// 留空时根据 latest_world.json 的 world_path 自动定位当前实例。
	AtumConfig string `json:"atum_config"`

	// SetSpawn 配置文件路径，用于把种子值映射为种子名称。
	// 留空时根据 latest_world.json 的 world_path 自动定位当前实例。
	SetSpawnConfig string `json:"setspawn_config"`

	// 中文译名映射文件路径，种子值 -> 中文译名。可留空以禁用。
	ZhNamesFile string `json:"zh_names_file"`

	// 各阶段时间 txt 的输出目录。
	OutputDir string `json:"output_dir"`

	// 时间模式："igt"（游戏内时间，默认）或 "rta"（真实时间）。
	TimeMode string `json:"time_mode"`

	// 轮询文件变化的间隔（毫秒）。默认 100。
	PollIntervalMs int `json:"poll_interval_ms"`

	// reset（进入新世界）时是否清空阶段时间 txt。默认 true。
	ClearOnReset bool `json:"clear_on_reset"`

	// reset 时写入阶段 txt 的占位内容；为空字符串表示清空成空文件。
	EmptyPlaceholder string `json:"empty_placeholder"`

	// 未能识别种子名称时，是否回退显示原始种子值。默认 true。
	ShowRawSeedFallback bool `json:"show_raw_seed_fallback"`
}

// DefaultConfig 返回带默认值的配置。
// speedrunigt 目录取当前用户主目录（跨用户名可移植）；
// atum/setspawn 路径默认留空，由程序根据当前实例自动定位。
func DefaultConfig() *Config {
	home, _ := os.UserHomeDir()
	cfg := &Config{
		SpeedrunIGTDir:     filepath.Join(home, "speedrunigt"),
		AtumConfig:         "",
		SetSpawnConfig:     "",
		ZhNamesFile:        "",
		OutputDir:          "seedpace",
		TimeMode:           "igt",
		PollIntervalMs:     100,
		ClearOnReset:       true,
		EmptyPlaceholder:   "",
		ShowRawSeedFallback: true,
	}
	return cfg
}

// LoadConfig 先取默认值，再尝试从 configPath 读取 JSON 覆盖（文件不存在则忽略）。
func LoadConfig(configPath string) (*Config, error) {
	cfg := DefaultConfig()
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil // 没有配置文件时使用默认值
		}
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}
	if cfg.PollIntervalMs <= 0 {
		cfg.PollIntervalMs = 100
	}
	if cfg.TimeMode != "igt" && cfg.TimeMode != "rta" {
		return nil, fmt.Errorf("非法 time_mode: %q（应为 igt 或 rta）", cfg.TimeMode)
	}
	return cfg, nil
}

// latestWorldFile 返回 SpeedRunIGT 的 latest_world.json 完整路径。
func (c *Config) latestWorldFile() string {
	return filepath.Join(c.SpeedrunIGTDir, "latest_world.json")
}

// zhNamesFileResolved 返回中文译名文件的解析路径：若配置为空则用可执行文件旁的 seed_names_zh.json。
func (c *Config) zhNamesFileResolved() string {
	if c.ZhNamesFile != "" {
		return c.ZhNamesFile
	}
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	return filepath.Join(dir, "seed_names_zh.json")
}

// outputDirResolved 把相对输出目录解析为基于可执行文件所在目录的绝对路径。
func (c *Config) outputDirResolved() string {
	if filepath.IsAbs(c.OutputDir) {
		return c.OutputDir
	}
	exe, _ := os.Executable()
	return filepath.Join(filepath.Dir(exe), c.OutputDir)
}

// findDotMinecraft 从 world_path 向上查找 .minecraft 目录并返回其路径。
// 例如 world_path = ".../instances/clock/.minecraft/saves/Set Speedrun #1"
// 返回 ".../instances/clock/.minecraft"。找不到时返回空字符串。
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

// atumConfigResolved 返回 atum.json 的路径：
// 手动配置了 AtumConfig 则优先使用；否则从 world_path 自动定位当前实例。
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

// setSpawnConfigResolved 返回 setspawn.json 的路径：
// 手动配置了 SetSpawnConfig 则优先使用；否则从 world_path 自动定位当前实例。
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

