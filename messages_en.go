//go:build !zh

package main

const (
	msgStarted           = "MCSR SSG SeedPace started"
	msgOutputDir         = "Output dir: %s"
	msgTimeMode          = "Time mode: %s"
	msgPollInterval      = "Poll interval: %dms"
	msgCtrlC             = "Press Ctrl+C to exit."
	msgConfigLoadFail    = "Failed to load config: %v"
	msgWarning           = "Warning: %v"
	msgOutputDirFail     = "Failed to create output dir: %v"
	msgReadWorldFail     = "Failed to read latest_world.json: %v"
	msgReadEventsFail    = "Failed to read events.log: %v"
	msgReadAtumFail      = "Failed to read atum.json: %v"
	msgWorldSwitch       = "[World] Switched to %s"
	msgSetSpawnLoadFail  = "Failed to load setspawn.json: %v"
	msgNamesLoaded       = "[Names] Loaded seed names: %s"
	msgEvent             = "[Event] %s = %s"
	msgSeed              = "[Seed] %s -> %s"
	msgWriteFail         = "Failed to write %s: %v"
	msgReadSetSpawnFail  = "Failed to read setspawn.json: %w"
	msgParseSetSpawnFail = "Failed to parse setspawn.json: %w"
	msgReadZhFail        = "Failed to read Chinese name file: %w"
	msgParseZhFail       = "Failed to parse Chinese name file: %w"
	msgConfigReadFail    = "Failed to read config file: %w"
	msgConfigParseFail   = "Failed to parse config file: %w"
	msgTimeModeInvalid   = "Invalid time_mode: %q (want igt or rta)"
	msgWebStarted        = "Web UI: http://127.0.0.1:%d"

	stageNether     = "Enter Nether"
	stageBastion    = "Enter Bastion"
	stageStronghold = "Enter Stronghold"
	stageEnd        = "Enter End"
	stageFinish     = "Finish"

	msgStateFinished = "Finished"
)
