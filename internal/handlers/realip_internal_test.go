package handlers

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/sirupsen/logrus/hooks/test"
	"github.com/spf13/viper"
)

// plan.md block 12: client headers such as X-Forwarded-For must not change the
// remote IP in the request log. Before, middleware.RealIP copied them into
// r.RemoteAddr unchecked (GO-2026-5777).
func TestRequestLog_IgnoresForwardedHeadersOfTheClient(t *testing.T) {
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	t.Setenv("KUBERNETES_SERVICE_PORT", "")
	t.Setenv("KUBECONFIG", filepath.Join(t.TempDir(), "missing-kubeconfig"))
	viper.Set("memory", true)
	t.Cleanup(viper.Reset)
	original := make(logrus.LevelHooks)
	for level, hooks := range logger.Hooks {
		original[level] = append([]logrus.Hook(nil), hooks...)
	}
	t.Cleanup(func() { logger.ReplaceHooks(original) })
	hook := test.NewLocal(logger)

	handler := NewHandler()

	for _, header := range []string{"X-Forwarded-For", "X-Real-IP", "True-Client-IP"} {
		hook.Reset()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "192.0.2.10:12345"
		req.Header.Set(header, "203.0.113.66")

		handler.ServeHTTP(httptest.NewRecorder(), req)

		var remoteIPs []any
		for _, entry := range hook.AllEntries() {
			if ip, ok := entry.Data["remote_ip"]; ok {
				remoteIPs = append(remoteIPs, ip)
			}
		}
		if len(remoteIPs) != 1 || remoteIPs[0] != "192.0.2.10" {
			t.Errorf("%s: remote_ip in the request log = %v, want [192.0.2.10]", header, remoteIPs)
		}
	}
}
