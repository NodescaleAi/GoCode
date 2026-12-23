package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Config struct {
	AppName  string `json:"app_name"`
	Version  string `json:"version"`
	Theme    string `json:"theme"`
	FontSize int    `json:"font_size"`
	AutoSave bool   `json:"auto_save"`
}

func Default() Config {
	return Config{
		AppName:  "GoCode",
		Version:  "0.1.0",
		Theme:    "dark",
		FontSize: 14,
		AutoSave: true,
	}
}

func (c Config) Save(path string) error {
	if path == "" {
		return errors.New("config path is empty")
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o600)
}

func Load(path string) (Config, error) {
	if path == "" {
		return Config{}, errors.New("config path is empty")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}
