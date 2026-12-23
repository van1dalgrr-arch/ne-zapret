package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	HostsURL   string `json:"hosts_url"`
	ProxyPort  int    `json:"proxy_port"`
	ListenAddr string `json:"listen_addr"`
}

// load читает конфиг из файла
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	if cfg.ProxyPort == 0 {
		cfg.ProxyPort = 8080
	}
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = "127.0.0.1"
	}
	return &cfg, nil
}

// save записывает конфиг в файл
func Save(path string, cfg *Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
