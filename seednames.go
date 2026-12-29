package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// SeedNames 保存种子值到名称的映射，支持英文名与中文译名。
// 中文译名优先于英文名，两者都缺失时回退到原始种子值。
type SeedNames struct {
	en map[string]string // seed -> seed_name（来自 setspawn.json）
	zh map[string]string // seed -> 中文译名（来自 seed_names_zh.json）
}

// NewSeedNames 返回映射，并加载内置中文译名（中文版编译时嵌入，英文版为空）。
func NewSeedNames() *SeedNames {
	s := &SeedNames{en: map[string]string{}, zh: map[string]string{}}
	var m map[string]string
	if err := json.Unmarshal([]byte(embeddedZhJSON), &m); err == nil {
		for k, v := range m {
			if v != "" {
				s.zh[k] = v
			}
		}
	}
	return s
}

// setspawnSeed 描述 setspawn.json 里 seeds 数组的单个元素。
// 社区配置中该字段出现过 seed_name 与 seedName 两种拼写，因此单独声明字段解析。
type setspawnSeed struct {
	Seed     string `json:"seed"`
	SeedName string `json:"seed_name"`
	SeedNameCamel string `json:"seedName"` // 个别条目误用驼峰，如 boat
}

// setspawnDoc 描述 setspawn.json 顶层结构。
type setspawnDoc struct {
	Seeds []setspawnSeed `json:"seeds"`
}

// LoadSetSpawn 读取 setspawn.json，填充英文名映射。
// 每次调用都会先清空旧映射，因此可安全地用于换实例后的重载。
// path 为空或文件不存在时清空英文名映射并返回 nil（不中断运行）。
func (s *SeedNames) LoadSetSpawn(path string) error {
	s.en = map[string]string{}
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("读取 setspawn.json 失败: %w", err)
	}
	var doc setspawnDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("解析 setspawn.json 失败: %w", err)
	}
	for _, item := range doc.Seeds {
		name := item.SeedName
		if name == "" {
			name = item.SeedNameCamel
		}
		if item.Seed != "" && name != "" {
			s.en[item.Seed] = name
		}
	}
	return nil
}

// LoadZhNames 读取中文译名映射文件（seed -> 中文名）。
// 文件不存在时返回 nil。
func (s *SeedNames) LoadZhNames(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("读取中文译名文件失败: %w", err)
	}
	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("解析中文译名文件失败: %w", err)
	}
	for k, v := range m {
		if v != "" {
			s.zh[k] = v
		}
	}
	return nil
}

// DisplayName 返回某个种子值的显示名称。
// 优先级：中文译名 > 英文名 > 原始种子值（受 showRaw 控制）。
func (s *SeedNames) DisplayName(seed string, showRaw bool) string {
	if z, ok := s.zh[seed]; ok && z != "" {
		return z
	}
	if e, ok := s.en[seed]; ok && e != "" {
		return e
	}
	if showRaw && seed != "" {
		return seed
	}
	return ""
}
