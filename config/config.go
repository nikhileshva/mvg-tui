package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	toml "github.com/pelletier/go-toml/v2"
)

// Config is the root configuration structure.
type Config struct {
	Version  int      `toml:"version"`
	Stations Stations `toml:"stations"`
	Settings Settings `toml:"settings"`
}

// Stations holds configured station names.
type Stations struct {
	Home   string `toml:"home"`
	Office string `toml:"office"`
}

// Settings holds application preferences.
type Settings struct {
	RefreshInterval string `toml:"refresh_interval"`
	ShowPlatform    *bool  `toml:"show_platform"`
}

// ShowPlatformOrDefault returns ShowPlatform, defaulting to true if unset.
func (s Settings) ShowPlatformOrDefault() bool {
	if s.ShowPlatform == nil {
		return true
	}
	return *s.ShowPlatform
}

// Default returns a Config with sensible defaults.
func Default() Config {
	showPlatform := true
	return Config{
		Version: 1,
		Settings: Settings{
			RefreshInterval: "30s",
			ShowPlatform:    &showPlatform,
		},
	}
}

// ConfigDir returns the path to the mvg-tui config directory.
func ConfigDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "mvg-tui")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", ".config", "mvg-tui")
	}

	return filepath.Join(home, ".config", "mvg-tui")
}

// ConfigPath returns the full path to the config file.
func ConfigPath() string {
	return filepath.Join(ConfigDir(), "config.toml")
}

// Load reads config from the default location.
func Load() (Config, error) {
	return LoadFrom(ConfigPath())
}

// LoadFrom reads config from a specific path.
func LoadFrom(path string) (Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("failed to read config: %w", err)
	}

	if err := toml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("failed to parse config %s: %w", path, err)
	}

	if cfg.Settings.RefreshInterval == "" {
		cfg.Settings.RefreshInterval = "30s"
	}
	if cfg.Settings.ShowPlatform == nil {
		showPlatform := true
		cfg.Settings.ShowPlatform = &showPlatform
	}

	return cfg, nil
}

// SaveTo writes the config file, creating parent directories when needed.
func (c *Config) SaveTo(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := toml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}
