package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_ValidConfig(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")
	content := `version = 1

[stations]
home = "Marienplatz"
office = "Garching-Forschungszentrum"

[settings]
refresh_interval = "30s"
show_platform = true
`
	if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFrom(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Stations.Home != "Marienplatz" {
		t.Errorf("expected Marienplatz, got %s", cfg.Stations.Home)
	}
	if cfg.Stations.Office != "Garching-Forschungszentrum" {
		t.Errorf("expected Garching-Forschungszentrum, got %s", cfg.Stations.Office)
	}
	if cfg.Settings.RefreshInterval != "30s" {
		t.Errorf("expected 30s, got %s", cfg.Settings.RefreshInterval)
	}
	if !cfg.Settings.ShowPlatformOrDefault() {
		t.Error("expected show_platform true")
	}
}

func TestLoad_FileNotFound_ReturnsDefaults(t *testing.T) {
	cfg, err := LoadFrom("/nonexistent/path/config.toml")
	if err != nil {
		t.Fatalf("expected no error for missing file, got: %v", err)
	}
	if cfg.Settings.RefreshInterval != "30s" {
		t.Errorf("expected default 30s, got %s", cfg.Settings.RefreshInterval)
	}
	if !cfg.Settings.ShowPlatformOrDefault() {
		t.Error("expected default show_platform true")
	}
}

func TestLoad_InvalidTOML(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(configPath, []byte("invalid [[[toml"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadFrom(configPath)
	if err == nil {
		t.Fatal("expected error for invalid TOML")
	}
}

func TestLoad_PartialConfig_FillsDefaults(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")
	content := `version = 1

[stations]
home = "Sendlinger Tor"
`
	if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFrom(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Stations.Home != "Sendlinger Tor" {
		t.Errorf("expected Sendlinger Tor, got %s", cfg.Stations.Home)
	}
	if cfg.Stations.Office != "" {
		t.Errorf("expected empty office, got %s", cfg.Stations.Office)
	}
	if cfg.Settings.RefreshInterval != "30s" {
		t.Errorf("expected default 30s, got %s", cfg.Settings.RefreshInterval)
	}
}

func TestConfigDir(t *testing.T) {
	dir := ConfigDir()
	if dir == "" {
		t.Fatal("ConfigDir returned empty string")
	}
}

func TestSave(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")

	cfg := Default()
	cfg.Stations.Home = "Münchner Freiheit"
	cfg.Stations.Office = "Garching-Hochbrück"

	if err := cfg.SaveTo(configPath); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	loaded, err := LoadFrom(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if loaded.Stations.Home != "Münchner Freiheit" {
		t.Errorf("expected Münchner Freiheit, got %s", loaded.Stations.Home)
	}
}
