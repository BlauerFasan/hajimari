package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/BlauerFasan/hajimari/internal/handlers"
	"github.com/spf13/viper"
)

// plan.md block 5: without a readable Kubernetes configuration the server still
// starts and serves the start page and the custom apps. Before, it crashed.
func TestNewHandler_WithoutKubernetesConfig_ServesStartpageAndCustomApps(t *testing.T) {
	// Not in a cluster, and KUBECONFIG points to a file that does not exist.
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	t.Setenv("KUBERNETES_SERVICE_PORT", "")
	t.Setenv("KUBECONFIG", filepath.Join(t.TempDir(), "missing-kubeconfig"))
	useDefaultConfig(t)
	viper.Set("memory", true)
	viper.Set("customApps", []map[string]any{{
		"group": "custom",
		"apps":  []map[string]any{{"name": "custom-app", "url": "https://custom.example"}},
	}})

	server := httptest.NewServer(handlers.NewHandler())
	t.Cleanup(server.Close)

	resp := do(t, http.MethodGet, server.URL+"/startpage/", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /startpage/ status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if got, want := listAppNames(t, server, "/apps/"), []string{"custom-app"}; !reflect.DeepEqual(got, want) {
		t.Errorf("apps = %q, want %q (only the custom apps)", got, want)
	}
}
