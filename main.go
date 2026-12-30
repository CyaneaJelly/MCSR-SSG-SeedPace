package main

import (
	"log"
	"os"
)

func main() {
	configPath := "config.json"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		log.Fatalf(msgConfigLoadFail, err)
	}

	names := NewSeedNames()
	if err := names.LoadZhNames(cfg.zhNamesFileResolved()); err != nil {
		log.Printf(msgWarning, err)
	}

	outDir := cfg.outputDirResolved()
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatalf(msgOutputDirFail, err)
	}

	t := &Tracker{cfg: cfg, names: names, outDir: outDir}

	log.Println(msgStarted)
	log.Printf(msgOutputDir, outDir)
	log.Printf(msgTimeMode, cfg.TimeMode)
	log.Printf(msgPollInterval, cfg.PollIntervalMs)
	log.Println(msgCtrlC)

	if cfg.WebEnabled {
		go startWebServer(t, cfg.WebPort)
	}

	t.Run()
}
