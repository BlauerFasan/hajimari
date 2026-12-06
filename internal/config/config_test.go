package config_test

import (
	"reflect"
	"testing"

	"github.com/BlauerFasan/hajimari/internal/config"
	"github.com/spf13/viper"
)

// resetViper clears the global viper state before and after a test,
// so that tests do not depend on each other.
func resetViper(t *testing.T) {
	t.Helper()
	viper.Reset()
	t.Cleanup(viper.Reset)
}

func TestSetDefaults_WithoutConfigFile(t *testing.T) {
	resetViper(t)
	config.SetDefaults()

	got, err := config.GetConfig()
	if err != nil {
		t.Fatalf("GetConfig() error = %v", err)
	}

	if got.Title != "Hajimari" {
		t.Errorf("Title = %q, want %q", got.Title, "Hajimari")
	}
	if got.DefaultSearchProvider != "Google" {
		t.Errorf("DefaultSearchProvider = %q, want %q", got.DefaultSearchProvider, "Google")
	}
	if len(got.SearchProviders) != 6 {
		t.Errorf("len(SearchProviders) = %d, want 6", len(got.SearchProviders))
	}
	if !got.ShowAppStatus {
		t.Errorf("ShowAppStatus = false, want true")
	}
	if got.DefaultEnable {
		t.Errorf("DefaultEnable = true, want false")
	}
}

func TestConfigExample_CanBeRead(t *testing.T) {
	resetViper(t)
	config.SetDefaults()
	viper.SetConfigFile("../../config.yaml.example")
	viper.SetConfigType("yaml") // the extension .example does not tell viper the format
	if err := viper.ReadInConfig(); err != nil {
		t.Fatalf("read config.yaml.example: %v", err)
	}

	got, err := config.GetConfig()
	if err != nil {
		t.Fatalf("GetConfig() error = %v", err)
	}

	if want := []string{"default", "downloads", "media"}; !reflect.DeepEqual(got.NamespaceSelector.MatchNames, want) {
		t.Errorf("NamespaceSelector.MatchNames = %q, want %q", got.NamespaceSelector.MatchNames, want)
	}
	if !got.DefaultEnable {
		t.Errorf("DefaultEnable = false, want true")
	}
}
