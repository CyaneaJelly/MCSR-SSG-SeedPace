package main

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// stageDef 描述一个需要展示的阶段：SpeedRunIGT 事件名 -> 输出文件名。
type stageDef struct {
	event string // events.log 中的事件 ID，如 rsg.enter_nether
	file  string // 输出的 txt 文件名
}

// stages 是固定种子速通关注的五个阶段，顺序即路线顺序。
var stages = []stageDef{
	{"rsg.enter_nether", "enter_nether.txt"},     // 进入地狱
	{"rsg.enter_bastion", "enter_bastion.txt"},   // 进入猪灵堡垒
	{"rsg.enter_stronghold", "enter_stronghold.txt"}, // 进入末地要塞
	{"rsg.enter_end", "enter_end.txt"},           // 进入末地
	{"rsg.credits", "finish.txt"},                // 完成（出字幕）
}

const seedFileName = "seed.txt"

// parsedEvent 是 events.log 中一行的解析结果。
// 行格式：<事件ID> <RTA毫秒> <IGT毫秒> [版本]
type parsedEvent struct {
	id  string
	rta int64
	igt int64
}

// parseEventLine 解析一行事件日志，无法解析时返回 ok=false。
func parseEventLine(line string) (ev parsedEvent, ok bool) {
	parts := strings.Fields(line)
	if len(parts) < 3 {
		return parsedEvent{}, false
	}
	rta, err1 := strconv.ParseInt(parts[1], 10, 64)
	igt, err2 := strconv.ParseInt(parts[2], 10, 64)
	if err1 != nil || err2 != nil {
		return parsedEvent{}, false
	}
	return parsedEvent{id: parts[0], rta: rta, igt: igt}, true
}

// Tracker 轮询本地文件、解析事件并写出 OBS 可采集的 txt。
type Tracker struct {
	cfg    *Config
	names  *SeedNames
	outDir string

	currentWorld string // 当前 world_path
	eventOffset  int64  // events.log 已消费的字节偏移
	currentSeed  string // 当前种子值

	loadedSetSpawnPath string // 上次加载 setspawn.json 的路径，换实例时据此重载
}

// Run 进入主循环，每隔 cfg.PollIntervalMs 轮询一次，直到进程被终止。
func (t *Tracker) Run() {
	interval := time.Duration(t.cfg.PollIntervalMs) * time.Millisecond
	for {
		t.update()
		time.Sleep(interval)
	}
}

// update 执行一轮轮询：世界切换 -> 事件 -> 种子。
func (t *Tracker) update() {
	if err := t.checkWorldChange(); err != nil {
		log.Printf("读取 latest_world.json 失败: %v", err)
	}
	if err := t.readEvents(); err != nil {
		log.Printf("读取 events.log 失败: %v", err)
	}
	if err := t.checkSeed(); err != nil {
		log.Printf("读取 atum.json 失败: %v", err)
	}
}

// checkWorldChange 检测 latest_world.json 指向的世界是否改变；改变即视为一次 reset。
func (t *Tracker) checkWorldChange() error {
	data, err := os.ReadFile(t.cfg.latestWorldFile())
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var doc struct {
		WorldPath string `json:"world_path"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return err
	}
	if doc.WorldPath == "" || doc.WorldPath == t.currentWorld {
		return nil
	}

	t.currentWorld = doc.WorldPath
	t.eventOffset = 0
	t.reloadSetSpawn()
	if t.cfg.ClearOnReset {
		t.clearStages()
	}
	log.Printf("[世界] 切换到 %s", filepath.Base(doc.WorldPath))
	return nil
}

// reloadSetSpawn 在当前世界切换后重载种子名称映射。
// setspawn.json 位于实例目录内，换实例时其路径随之变化，因此需要重新加载。
func (t *Tracker) reloadSetSpawn() {
	sp := t.cfg.setSpawnConfigResolved(t.currentWorld)
	if sp == t.loadedSetSpawnPath {
		return
	}
	if err := t.names.LoadSetSpawn(sp); err != nil {
		log.Printf("加载 setspawn.json 失败: %v", err)
	} else {
		log.Printf("[名称] 加载种子名称映射: %s", sp)
	}
	t.loadedSetSpawnPath = sp
}

// readEvents 增量读取当前世界的 events.log，解析新出现的阶段事件并写盘。
func (t *Tracker) readEvents() error {
	if t.currentWorld == "" {
		return nil
	}
	path := filepath.Join(t.currentWorld, "speedrunigt", "events.log")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // 世界刚创建，还没有事件日志
		}
		return err
	}

	if int64(len(data)) < t.eventOffset {
		t.eventOffset = 0 // 日志被截断（例如同世界内被重置）
	}
	chunk := data[t.eventOffset:]

	// 只处理以换行结尾的完整行，避免解析到半写入的行。
	lastNL := bytes.LastIndexByte(chunk, '\n')
	process := chunk
	if lastNL >= 0 {
		process = chunk[:lastNL]
		t.eventOffset += int64(lastNL) + 1
	}

	for _, line := range strings.Split(string(process), "\n") {
		t.handleEventLine(strings.TrimSpace(line))
	}
	return nil
}

// handleEventLine 若该行是关注的阶段事件，则写出对应 txt。
func (t *Tracker) handleEventLine(line string) {
	if line == "" {
		return
	}
	ev, ok := parseEventLine(line)
	if !ok {
		return
	}
	for _, st := range stages {
		if ev.id != st.event {
			continue
		}
		ms := ev.igt
		if t.cfg.TimeMode == "rta" {
			ms = ev.rta
		}
		t.writeStage(st.file, ms)
		log.Printf("[事件] %s = %s", st.file, FormatTime(ms))
		return
	}
}

// checkSeed 读取 atum.json 的 seed 字段，变化时更新 seed.txt。
func (t *Tracker) checkSeed() error {
	atumPath := t.cfg.atumConfigResolved(t.currentWorld)
	if atumPath == "" {
		return nil
	}
	data, err := os.ReadFile(atumPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var doc struct {
		Seed string `json:"seed"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return err
	}
	if doc.Seed == "" || doc.Seed == t.currentSeed {
		return nil
	}

	t.currentSeed = doc.Seed
	name := t.names.DisplayName(doc.Seed, t.cfg.ShowRawSeedFallback)
	t.writeSeed(name)
	log.Printf("[种子] %s -> %s", doc.Seed, name)
	return nil
}

// clearStages 清空所有阶段 txt（reset 时调用），写入占位内容。
func (t *Tracker) clearStages() {
	for _, st := range stages {
		t.writeStage(st.file, -1)
	}
}

// writeStage 写单个阶段 txt；ms < 0 表示清空。
func (t *Tracker) writeStage(file string, ms int64) {
	var content string
	if ms < 0 {
		content = t.cfg.EmptyPlaceholder
	} else {
		content = FormatTime(ms)
	}
	t.writeFile(file, content)
}

// writeSeed 写种子名称 txt。
func (t *Tracker) writeSeed(name string) {
	t.writeFile(seedFileName, name)
}

// writeFile 原子地把内容写入输出目录下的文件（先写临时文件再重命名）。
func (t *Tracker) writeFile(file, content string) {
	path := filepath.Join(t.outDir, file)
	if err := writeFileAtomic(path, content); err != nil {
		log.Printf("写入 %s 失败: %v", file, err)
	}
}

// writeFileAtomic 先写同目录临时文件，再重命名覆盖目标，避免读者读到半截内容。
func writeFileAtomic(path, content string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".seedpace-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // 重命名成功后该文件已不存在，Remove 静默失败即可

	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
