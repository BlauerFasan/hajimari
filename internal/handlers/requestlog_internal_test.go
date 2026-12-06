package handlers

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"sort"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/sirupsen/logrus/hooks/test"
	"github.com/spf13/viper"
)

// plan.md block 13: characterizes the request log entry, so the update of
// github.com/chi-middleware/logrus-logger shows a change of level, message or fields.
func TestRequestLog_EntryLevelMessageAndFields(t *testing.T) {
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
	hook.Reset()
	req := httptest.NewRequest(http.MethodGet, "/bookmarks", nil)
	req.RemoteAddr = "192.0.2.10:12345"
	handler.ServeHTTP(httptest.NewRecorder(), req)

	var entry *logrus.Entry
	for _, e := range hook.AllEntries() {
		if _, ok := e.Data["remote_ip"]; ok {
			if entry != nil {
				t.Fatalf("more than one request log entry")
			}
			entry = e
		}
	}
	if entry == nil {
		t.Fatalf("no request log entry")
	}

	if entry.Level != logrus.InfoLevel {
		t.Errorf("level = %v, want info", entry.Level)
	}
	if entry.Message != "http://example.com/bookmarks" {
		t.Errorf("message = %q, want %q", entry.Message, "http://example.com/bookmarks")
	}
	var keys []string
	for k := range entry.Data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	wantKeys := []string{"bytes", "category", "duration", "duration_display", "method", "proto", "remote_ip", "request_id", "status_code"}
	if !slices.Equal(keys, wantKeys) {
		t.Errorf("fields = %q, want %q", keys, wantKeys)
	}
	for k, want := range map[string]any{
		"category":    "router",
		"method":      "GET",
		"proto":       "HTTP/1.1",
		"remote_ip":   "192.0.2.10",
		"status_code": http.StatusOK,
	} {
		if got := entry.Data[k]; got != want {
			t.Errorf("%s = %v (%T), want %v (%T)", k, got, got, want, want)
		}
	}
}
