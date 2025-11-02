package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// LoadPacket читает JSON/YAML и нормализует Targets
func LoadPacket(path string) (*PacketConfig, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var pc PacketConfig
	switch ext := filepath.Ext(path); ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(b, &pc); err != nil {
			return nil, err
		}
	default:
		if err := json.Unmarshal(b, &pc); err != nil {
			return nil, err
		}
	}
	// нормализуем Targets: строки превращаем в Target{Path:str}
	var out []any
	for _, t := range pc.Targets {
		switch v := t.(type) {
		case string:
			out = append(out, Target{Path: v})
		case map[string]any:
			var tg Target
			if p, ok := v["path"].(string); ok {
				tg.Path = p
			}
			if ex, ok := v["exclude"].(string); ok {
				tg.Exclude = ex
			}
			if tg.Path == "" {
				return nil, errors.New("target.path is empty")
			}
			out = append(out, tg)
		default:
			return nil, errors.New("invalid target entry")
		}
	}
	pc.Targets = out
	return &pc, nil
}

// LoadPackages читает JSON/YAML
func LoadPackages(path string) (*PackagesConfig, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var pc PackagesConfig
	switch ext := filepath.Ext(path); ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(b, &pc); err != nil {
			return nil, err
		}
	default:
		if err := json.Unmarshal(b, &pc); err != nil {
			return nil, err
		}
	}
	return &pc, nil
}

// Exists — утилита проверки существования файла/каталога
func Exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil || !errors.Is(err, fs.ErrNotExist)
}
