package kube_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/BlauerFasan/hajimari/internal/kube"
)

// plan.md block 5: without a readable Kubernetes configuration the clients
// return an error that explains why, instead of crashing.
func TestClients_WithoutKubernetesConfig_ReturnAnExplainingError(t *testing.T) {
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	t.Setenv("KUBERNETES_SERVICE_PORT", "")
	missing := filepath.Join(t.TempDir(), "missing-kubeconfig")
	t.Setenv("KUBECONFIG", missing)

	_, kubeErr := kube.GetClient()
	_, dynErr := kube.GetDynamicClient()

	for name, err := range map[string]error{"GetClient": kubeErr, "GetDynamicClient": dynErr} {
		if err == nil {
			t.Errorf("%s() error = nil, want an error", name)
			continue
		}
		if !strings.Contains(err.Error(), missing) {
			t.Errorf("%s() error = %q, want it to name the kubeconfig %q", name, err, missing)
		}
	}
}
