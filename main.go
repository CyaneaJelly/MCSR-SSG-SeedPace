package main

import (
	"log"
	"os"
)

// main 是程序入口：加载配置与名称映射，初始化 Tracker 并进入轮询循环。
//
// 用法：
//
//	seedpace.exe            # 使用同目录 config.json（不存在则用默认值）
//	seedpace.exe 配置.json   # 指定配置文件
func main() {
	configPath := "config.json"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	names := NewSeedNames()
	// setspawn.json 的英文名映射由 Tracker 在检测到世界后按需加载（换实例会自动重载）。
	if err := names.LoadZhNames(cfg.zhNamesFileResolved()); err != nil {
		log.Printf("警告: %v", err)
	}

	outDir := cfg.outputDirResolved()
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatalf("创建输出目录失败: %v", err)
	}

	t := &Tracker{cfg: cfg, names: names, outDir: outDir}

	log.Println("MCSR SSG PaceTracker 已启动")
	log.Printf("输出目录: %s", outDir)
	log.Printf("时间模式: %s", cfg.TimeMode)
	log.Printf("轮询间隔: %dms", cfg.PollIntervalMs)
	log.Println("按 Ctrl+C 退出。")

	t.Run()
}
