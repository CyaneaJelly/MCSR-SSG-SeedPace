//go:build zh

package main

const (
	msgStarted           = "MCSR SSG SeedPace 已启动"
	msgOutputDir         = "输出目录: %s"
	msgTimeMode          = "时间模式: %s"
	msgPollInterval      = "轮询间隔: %dms"
	msgCtrlC             = "按 Ctrl+C 退出。"
	msgConfigLoadFail    = "加载配置失败: %v"
	msgWarning           = "警告: %v"
	msgOutputDirFail     = "创建输出目录失败: %v"
	msgReadWorldFail     = "读取 latest_world.json 失败: %v"
	msgReadEventsFail    = "读取 events.log 失败: %v"
	msgReadAtumFail      = "读取 atum.json 失败: %v"
	msgWorldSwitch       = "[世界] 切换到 %s"
	msgSetSpawnLoadFail  = "加载 setspawn.json 失败: %v"
	msgNamesLoaded       = "[名称] 加载种子名称映射: %s"
	msgEvent             = "[事件] %s = %s"
	msgSeed              = "[种子] %s -> %s"
	msgWriteFail         = "写入 %s 失败: %v"
	msgReadSetSpawnFail  = "读取 setspawn.json 失败: %w"
	msgParseSetSpawnFail = "解析 setspawn.json 失败: %w"
	msgReadZhFail        = "读取中文译名文件失败: %w"
	msgParseZhFail       = "解析中文译名文件失败: %w"
	msgConfigReadFail    = "读取配置文件失败: %w"
	msgConfigParseFail   = "解析配置文件失败: %w"
	msgTimeModeInvalid   = "非法 time_mode: %q（应为 igt 或 rta）"
	msgWebStarted        = "网页界面: http://127.0.0.1:%d"

	stageNether     = "进入地狱"
	stageBastion    = "进入猪灵堡垒"
	stageStronghold = "进入末地要塞"
	stageEnd        = "进入末地"
	stageFinish     = "完成"

	msgStateFinished = "已完成"
)
