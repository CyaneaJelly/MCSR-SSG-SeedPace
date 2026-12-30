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

type stageDef struct {
	event string
	file  string
}

var stages = []stageDef{
	{"rsg.enter_nether", "enter_nether.txt"},
	{"rsg.enter_bastion", "enter_bastion.txt"},
	{"rsg.enter_stronghold", "enter_stronghold.txt"},
	{"rsg.enter_end", "enter_end.txt"},
	{"rsg.credits", "finish.txt"},
}

const seedFileName = "seed.txt"

type parsedEvent struct {
	id  string
	rta int64
	igt int64
}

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

type Tracker struct {
	cfg    *Config
	names  *SeedNames
	outDir string

	currentWorld string
	eventOffset  int64
	currentSeed  string

	loadedSetSpawnPath string
}

func (t *Tracker) Run() {
	interval := time.Duration(t.cfg.PollIntervalMs) * time.Millisecond
	for {
		t.update()
		time.Sleep(interval)
	}
}

func (t *Tracker) update() {
	if err := t.checkWorldChange(); err != nil {
		log.Printf(msgReadWorldFail, err)
	}
	if err := t.readEvents(); err != nil {
		log.Printf(msgReadEventsFail, err)
	}
	if err := t.checkSeed(); err != nil {
		log.Printf(msgReadAtumFail, err)
	}
}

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
	log.Printf(msgWorldSwitch, filepath.Base(doc.WorldPath))
	return nil
}

func (t *Tracker) reloadSetSpawn() {
	sp := t.cfg.setSpawnConfigResolved(t.currentWorld)
	if sp == t.loadedSetSpawnPath {
		return
	}
	if err := t.names.LoadSetSpawn(sp); err != nil {
		log.Printf(msgSetSpawnLoadFail, err)
	} else {
		log.Printf(msgNamesLoaded, sp)
	}
	t.loadedSetSpawnPath = sp
}

func (t *Tracker) readEvents() error {
	if t.currentWorld == "" {
		return nil
	}
	path := filepath.Join(t.currentWorld, "speedrunigt", "events.log")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	if int64(len(data)) < t.eventOffset {
		t.eventOffset = 0
	}
	chunk := data[t.eventOffset:]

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
		log.Printf(msgEvent, st.file, FormatTime(ms))
		return
	}
}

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
	log.Printf(msgSeed, doc.Seed, name)
	return nil
}

func (t *Tracker) clearStages() {
	for _, st := range stages {
		t.writeStage(st.file, -1)
	}
}

func (t *Tracker) writeStage(file string, ms int64) {
	var content string
	if ms < 0 {
		content = t.cfg.EmptyPlaceholder
	} else {
		content = FormatTime(ms)
	}
	t.writeFile(file, content)
}

func (t *Tracker) writeSeed(name string) {
	t.writeFile(seedFileName, name)
}

func (t *Tracker) writeFile(file, content string) {
	path := filepath.Join(t.outDir, file)
	if err := writeFileAtomic(path, content); err != nil {
		log.Printf(msgWriteFail, file, err)
	}
}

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
	defer os.Remove(tmpName)

	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
