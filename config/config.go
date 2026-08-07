package config

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	DefaultURL     string   `yaml:"defaultUrl"`
	OutputFormat   string   `yaml:"outputFormat"`
	BrowserMode    bool     `yaml:"browserMode"`
	CacheEnabled   bool     `yaml:"cacheEnabled"`
	CacheDir       string   `yaml:"cacheDir"`
	Parallel       bool     `yaml:"parallel"`
	MaxParallel    int      `yaml:"maxParallel"`
	AllowedDomains []string `yaml:"allowedDomains"`
}

var DefaultConfig = Config{
	OutputFormat: "table",
	CacheEnabled: false,
	CacheDir:     "~/.goscrape/cache",
	MaxParallel:  4,
}

func configPath() (string, error) {
	usr, err := user.Current()
	if err != nil {
		return "", err
	}
	return filepath.Join(usr.HomeDir, ".goscrape.yaml"), nil
}

func Load() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return nil, fmt.Errorf("failed to get config path: %w", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &DefaultConfig, nil
		}
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	if cfg.OutputFormat == "" {
		cfg.OutputFormat = DefaultConfig.OutputFormat
	}
	if cfg.MaxParallel == 0 {
		cfg.MaxParallel = DefaultConfig.MaxParallel
	}
	if cfg.CacheDir == "" {
		cfg.CacheDir = DefaultConfig.CacheDir
	}

	return &cfg, nil
}

func Save(cfg *Config) error {
	path, err := configPath()
	if err != nil {
		return fmt.Errorf("failed to get config path: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	return os.WriteFile(path, data, 0644)
}

func GetCachePath(url string) (string, error) {
	usr, err := user.Current()
	if err != nil {
		return "", err
	}
	cacheDir := filepath.Join(usr.HomeDir, ".goscrape", "cache")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return "", err
	}
	filename := fmt.Sprintf("%x.html", hashURL(url))
	return filepath.Join(cacheDir, filename), nil
}

func hashURL(url string) uint64 {
	var h uint64
	for _, c := range url {
		h = h*31 + uint64(c)
	}
	return h
}
