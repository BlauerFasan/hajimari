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

// plan.md block 13: characterizes the CORS headers of the configuration in
// handler.go, so the update of github.com/go-chi/cors shows any change.
func newCORSHandler(t *testing.T) http.Handler {
	t.Helper()
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	t.Setenv("KUBERNETES_SERVICE_PORT", "")
	t.Setenv("KUBECONFIG", filepath.Join(t.TempDir(), "missing-kubeconfig"))
	useDefaultConfig(t)
	viper.Set("memory", true)
	return handlers.NewHandler()
}

func corsHeaders(h http.Header) http.Header {
	out := http.Header{}
	for _, k := range []string{
		"Access-Control-Allow-Origin",
		"Access-Control-Allow-Methods",
		"Access-Control-Allow-Headers",
		"Access-Control-Allow-Credentials",
		"Access-Control-Expose-Headers",
		"Access-Control-Max-Age",
		"Vary",
	} {
		if v := h.Values(k); len(v) > 0 {
			out[k] = v
		}
	}
	return out
}

func TestCORS_Preflight(t *testing.T) {
	handler := newCORSHandler(t)
	req := httptest.NewRequest(http.MethodOptions, "/startpage/", nil)
	req.Header.Set("Origin", "https://start.example")
	req.Header.Set("Access-Control-Request-Method", http.MethodPut)
	req.Header.Set("Access-Control-Request-Headers", "Content-Type")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	want := http.Header{
		"Access-Control-Allow-Origin":  {"https://start.example"},
		"Access-Control-Allow-Methods": {"PUT"},
		"Access-Control-Allow-Headers": {"Content-Type"},
		"Access-Control-Max-Age":       {"300"},
		"Vary":                         {"Origin", "Access-Control-Request-Method", "Access-Control-Request-Headers"},
	}
	if got := corsHeaders(rec.Header()); !reflect.DeepEqual(got, want) {
		t.Errorf("CORS headers of the preflight:\n got %v\nwant %v", got, want)
	}
}

func TestCORS_SimpleRequest(t *testing.T) {
	handler := newCORSHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/bookmarks", nil)
	req.Header.Set("Origin", "https://start.example")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	want := http.Header{
		"Access-Control-Allow-Origin":   {"https://start.example"},
		"Access-Control-Expose-Headers": {"Link"},
		"Vary":                          {"Origin"},
	}
	if got := corsHeaders(rec.Header()); !reflect.DeepEqual(got, want) {
		t.Errorf("CORS headers of GET /bookmarks:\n got %v\nwant %v", got, want)
	}
}

// Counter-check: AllowedOrigins only allows http:// and https:// origins.
func TestCORS_OtherSchemeIsNotAllowed(t *testing.T) {
	handler := newCORSHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/bookmarks", nil)
	req.Header.Set("Origin", "chrome-extension://abcdef")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if got := rec.Header().Values("Access-Control-Allow-Origin"); len(got) != 0 {
		t.Errorf("Access-Control-Allow-Origin = %q, want none for a chrome-extension:// origin", got)
	}
}
