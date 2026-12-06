package config_test

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/BlauerFasan/hajimari/internal/config"
	"github.com/spf13/viper"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata/")

// plan.md block 13: characterizes the complete configuration that GetConfig
// returns, so the update of viper (and its decoder mapstructure) shows any
// change. The golden files were written with viper v1.13.0.
func checkGolden(t *testing.T, name string) {
	t.Helper()
	got, err := config.GetConfig()
	if err != nil {
		t.Fatalf("GetConfig() error = %v", err)
	}
	data, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if string(append(data, '\n')) != string(want) {
		t.Errorf("GetConfig() differs from %s:\n got %s", path, data)
	}
}

func TestGetConfig_Defaults_Golden(t *testing.T) {
	resetViper(t)
	config.SetDefaults()
	checkGolden(t, "defaults.golden.json")
}

func TestGetConfig_ConfigExample_Golden(t *testing.T) {
	resetViper(t)
	config.SetDefaults()
	viper.SetConfigFile("../../config.yaml.example")
	viper.SetConfigType("yaml")
	if err := viper.ReadInConfig(); err != nil {
		t.Fatalf("read config.yaml.example: %v", err)
	}
	checkGolden(t, "config-example.golden.json")
}

// The server calls viper.AutomaticEnv() (cmd/hajimari/main.go), so an
// environment variable overrides a key of the configuration file.
func TestGetConfig_EnvironmentOverridesConfigFile(t *testing.T) {
	resetViper(t)
	config.SetDefaults()
	viper.AutomaticEnv()
	viper.SetConfigFile("../../config.yaml.example")
	viper.SetConfigType("yaml")
	if err := viper.ReadInConfig(); err != nil {
		t.Fatalf("read config.yaml.example: %v", err)
	}
	t.Setenv("TITLE", "From the environment")
	t.Setenv("DEFAULTENABLE", "false")

	got, err := config.GetConfig()
	if err != nil {
		t.Fatalf("GetConfig() error = %v", err)
	}
	if got.Title != "From the environment" {
		t.Errorf("Title = %q, want %q", got.Title, "From the environment")
	}
	if got.DefaultEnable {
		t.Errorf("DefaultEnable = true, want false from the environment")
	}
}
