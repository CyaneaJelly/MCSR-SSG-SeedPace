package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type SeedNames struct {
	en map[string]string
	zh map[string]string
}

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

type setspawnSeed struct {
	Seed          string `json:"seed"`
	SeedName      string `json:"seed_name"`
	SeedNameCamel string `json:"seedName"`
}

type setspawnDoc struct {
	Seeds []setspawnSeed `json:"seeds"`
}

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
		return fmt.Errorf(msgReadSetSpawnFail, err)
	}
	var doc setspawnDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf(msgParseSetSpawnFail, err)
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

func (s *SeedNames) LoadZhNames(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf(msgReadZhFail, err)
	}
	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		return fmt.Errorf(msgParseZhFail, err)
	}
	for k, v := range m {
		if v != "" {
			s.zh[k] = v
		}
	}
	return nil
}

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
