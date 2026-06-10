package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const DefaultModel = "qwen3:8b"

type Config struct {
	Model string `json:"model"`
}

func Load() Config {
	cfg := Config{Model: DefaultModel}
	home, err := os.UserHomeDir()
	if err != nil {
		return cfg
	}
	f, err := os.Open(filepath.Join(home, ".config", "llmchat", "config.json"))
	if err != nil {
		return cfg
	}
	defer f.Close()
	_ = json.NewDecoder(f).Decode(&cfg)
	if cfg.Model == "" {
		cfg.Model = DefaultModel
	}
	return cfg
}

func Save(cfg Config) {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	dir := filepath.Join(home, ".config", "llmchat")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return
	}
	f, err := os.Create(filepath.Join(dir, "config.json"))
	if err != nil {
		return
	}
	defer f.Close()
	_ = json.NewEncoder(f).Encode(cfg)
}
