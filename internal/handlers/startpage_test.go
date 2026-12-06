package handlers_test

import (
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/BlauerFasan/hajimari/internal/config"
	"github.com/BlauerFasan/hajimari/internal/handlers"
	"github.com/BlauerFasan/hajimari/internal/log"
	"github.com/BlauerFasan/hajimari/internal/models"
	"github.com/BlauerFasan/hajimari/internal/services"
	"github.com/BlauerFasan/hajimari/internal/stores"
	"github.com/spf13/viper"
)

// useDefaultConfig gives the global viper configuration, which the handlers read,
// only the defaults, and clears it again after the test.
func useDefaultConfig(t *testing.T) {
	t.Helper()
	viper.Reset()
	t.Cleanup(viper.Reset)
	config.SetDefaults()
}

// newStartpageServer serves only the start page resource with the memory store
// and the default configuration. handlers.NewHandler is not used, because it
// always starts the app service, which needs a Kubernetes configuration (plan.md, block 5).
func newStartpageServer(t *testing.T) *httptest.Server {
	t.Helper()
	useDefaultConfig(t)

	service := services.NewStartpageService(stores.NewMemoryStore(), log.New())
	server := httptest.NewServer(handlers.NewStartpageResource(service).StartpageRoutes())
	t.Cleanup(server.Close)
	return server
}

// do sends a request with an optional JSON body and decodes a JSON response into out, if out is not nil.
func do(t *testing.T, method, url, body string, out any) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatalf("new request %s %s: %v", method, url, err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close response body of %s %s: %v", method, url, err)
		}
	}()
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatalf("decode response of %s %s: %v", method, url, err)
		}
	}
	return resp
}

func TestCreateStartpage_ReturnsCreatedWithIDAndCanBeRead(t *testing.T) {
	server := newStartpageServer(t)
	wantBookmarks := []models.BookmarkGroup{{
		Group: "Docs",
		Bookmarks: []models.Bookmark{
			{Name: "Example", Icon: "mdi:book", URL: "https://docs.example", TargetBlank: true},
		},
	}}
	body, err := json.Marshal(models.Startpage{Name: "Test", Bookmarks: wantBookmarks})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	var created models.Startpage
	resp := do(t, http.MethodPost, server.URL+"/", string(body), &created)

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
	if len(created.ID) != 21 {
		t.Fatalf("ID = %q has %d characters, want 21", created.ID, len(created.ID))
	}

	var got models.Startpage
	resp = do(t, http.MethodGet, server.URL+"/"+created.ID, "", &got)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if !reflect.DeepEqual(got.Bookmarks, wantBookmarks) {
		t.Errorf("GET bookmarks = %+v, want %+v", got.Bookmarks, wantBookmarks)
	}
}

func TestGetStartpage_UnknownID_IsNotFound(t *testing.T) {
	server := newStartpageServer(t)

	resp := do(t, http.MethodGet, server.URL+"/unknownStartpageID000", "", nil)

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("GET status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

func TestUpdateStartpage_ChangesName(t *testing.T) {
	server := newStartpageServer(t)
	id := createStartpage(t, server, `{"name":"Before"}`)

	resp := do(t, http.MethodPut, server.URL+"/"+id, `{"name":"After"}`, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var got models.Startpage
	resp = do(t, http.MethodGet, server.URL+"/"+id, "", &got)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if got.Name != "After" {
		t.Errorf("GET name = %q, want %q", got.Name, "After")
	}
}

// createStartpage creates a start page from the JSON body and returns its ID.
func createStartpage(t *testing.T, server *httptest.Server, body string) string {
	t.Helper()
	var created models.Startpage
	resp := do(t, http.MethodPost, server.URL+"/", body, &created)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
	return created.ID
}

func TestDeleteStartpage_ThenGetIsNotFound(t *testing.T) {
	server := newStartpageServer(t)
	id := createStartpage(t, server, `{"name":"Doomed"}`)

	resp := do(t, http.MethodDelete, server.URL+"/"+id, "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("DELETE status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	resp = do(t, http.MethodGet, server.URL+"/"+id, "", nil)

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("GET after DELETE status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

func TestGetDefaultStartpage_ReturnsConfigValuesAndGlobalBookmarks(t *testing.T) {
	server := newStartpageServer(t)
	// Set like a config file would, after the defaults.
	viper.Set("title", "Cluster Start")
	viper.Set("globalBookmarks", []map[string]any{{
		"group": "Docs",
		"bookmarks": []map[string]any{
			{"name": "Example", "icon": "mdi:book", "url": "https://docs.example"},
		},
	}})

	var got models.Startpage
	resp := do(t, http.MethodGet, server.URL+"/", "", &got)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if got.Title != "Cluster Start" {
		t.Errorf("Title = %q, want %q (from the configuration)", got.Title, "Cluster Start")
	}
	if got.DefaultSearchProvider != "Google" {
		t.Errorf("DefaultSearchProvider = %q, want %q (default of the configuration)", got.DefaultSearchProvider, "Google")
	}
	wantBookmarks := []models.BookmarkGroup{{
		Group:     "Docs",
		Bookmarks: []models.Bookmark{{Name: "Example", Icon: "mdi:book", URL: "https://docs.example"}},
	}}
	if !reflect.DeepEqual(got.Bookmarks, wantBookmarks) {
		t.Errorf("Bookmarks = %+v, want %+v (globalBookmarks)", got.Bookmarks, wantBookmarks)
	}
}

// The frontend relies on an empty list instead of null (bookmarks.length in BookmarkList).
func TestGetStartpage_StoredWithoutBookmarks_ReturnsEmptyListNotNull(t *testing.T) {
	server := newStartpageServer(t)
	id := createStartpage(t, server, `{"name":"Without bookmarks"}`)

	var got map[string]json.RawMessage
	resp := do(t, http.MethodGet, server.URL+"/"+id, "", &got)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if bookmarks := string(got["bookmarks"]); bookmarks != "[]" {
		t.Errorf(`"bookmarks" = %s, want []`, bookmarks)
	}
}

// plan.md block 5, decision M: if merging configuration and start page fails,
// the response is 500 and the error names the start page, so the broken file can be found.
// Before, the merge error was swallowed: the 500 only came by accident from rendering
// the unmerged start page, with a bare "json: unsupported value" and no log entry.
func TestGetStartpage_MergeFails_ServerErrorNamingTheStartpage(t *testing.T) {
	const id = "108ZTGB77K09P4QJfu4vG"
	// JSON cannot represent +Inf, YAML can (.inf), so a stored start page can contain it.
	store := &countingStore{
		known: map[string]bool{id: true},
		startpage: &models.Startpage{
			ID:     id,
			Name:   "Broken",
			Groups: []map[string]interface{}{{"weight": math.Inf(1)}},
		},
	}
	server := newCountingStartpageServer(t, store)

	resp, err := http.Get(server.URL + "/" + id)
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	if closeErr := resp.Body.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("GET status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}
	if !strings.Contains(string(body), id) {
		t.Errorf("body = %q, want the error to name the start page %q", body, id)
	}
}
