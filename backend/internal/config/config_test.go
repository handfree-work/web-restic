package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"octoback/octoback/internal/config"
)

func TestLoadDevConfigAndModeOverride(t *testing.T) {
	configDir := t.TempDir()
	writeConfig(t, configDir, "dev.yaml", `
name: OctoBack
mode: dev
server:
  port: ":3000"
database:
  path: "./data/db.sqlite"
`)
	writeConfig(t, configDir, "prod.yaml", `
mode: prod
server:
  port: ":8080"
`)

	cfg, err := config.Load(configDir, "prod")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Mode != "prod" {
		t.Fatalf("Mode = %q, want prod", cfg.Mode)
	}
	if cfg.Server.Port != ":8080" {
		t.Fatalf("Server.Port = %q, want :8080", cfg.Server.Port)
	}
	if cfg.Database.Path != "./data/db.sqlite" {
		t.Fatalf("Database.Path = %q, want ./data/db.sqlite", cfg.Database.Path)
	}
}

func TestLoadUsesDevConfigWhenModeIsDev(t *testing.T) {
	configDir := t.TempDir()
	writeConfig(t, configDir, "dev.yaml", "mode: dev\nserver:\n  port: ':3000'\n")

	cfg, err := config.Load(configDir, "dev")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Server.Port != ":3000" {
		t.Fatalf("Server.Port = %q, want :3000", cfg.Server.Port)
	}
}

func TestLoadKeysCreatesAndReusesYAMLKeys(t *testing.T) {
	directory := t.TempDir()
	first, err := config.LoadKeys(directory)
	if err != nil {
		t.Fatal(err)
	}
	if first.JWTSecret == "" || first.PluginMasterKey == "" {
		t.Fatalf("generated keys = %#v", first)
	}
	content, err := os.ReadFile(filepath.Join(directory, "sys.keys"))
	if err != nil || !strings.Contains(string(content), "jwtSecret:") || !strings.Contains(string(content), "pluginMasterKey:") {
		t.Fatalf("sys.keys = %q, error = %v", content, err)
	}
	second, err := config.LoadKeys(directory)
	if err != nil || *second != *first {
		t.Fatalf("reloaded keys = %#v, error = %v; want %#v", second, err, first)
	}
}

func TestLoadKeysFillsMissingValuesAndRejectsInvalidYAML(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "sys.keys"), []byte("jwtSecret: retained\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	keys, err := config.LoadKeys(directory)
	if err != nil || keys.JWTSecret != "retained" || keys.PluginMasterKey == "" {
		t.Fatalf("keys = %#v, error = %v", keys, err)
	}
	if err := os.WriteFile(filepath.Join(directory, "sys.keys"), []byte("[invalid"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := config.LoadKeys(directory); err == nil {
		t.Fatal("expected invalid YAML to fail")
	}
}

func writeConfig(t *testing.T, directory, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
}
