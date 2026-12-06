package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BlauerFasan/hajimari/internal/handlers"
)

// The frontend relies on an empty list instead of null, like for the start page bookmarks.
func TestListBookmarks_WithoutGlobalBookmarks_ReturnsEmptyListNotNull(t *testing.T) {
	useDefaultConfig(t)
	server := httptest.NewServer(handlers.NewBookmarkResource().BookmarkRoutes())
	t.Cleanup(server.Close)

	var got json.RawMessage
	resp := do(t, http.MethodGet, server.URL+"/", "", &got)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if string(got) != "[]" {
		t.Errorf("body = %s, want []", got)
	}
}
