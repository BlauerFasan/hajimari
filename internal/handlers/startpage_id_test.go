package handlers_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BlauerFasan/hajimari/internal/handlers"
	"github.com/BlauerFasan/hajimari/internal/log"
	"github.com/BlauerFasan/hajimari/internal/models"
	"github.com/BlauerFasan/hajimari/internal/services"
)

// countingStore is a start page store that knows a fixed set of IDs and counts every call.
// If startpage is set, GetStartpage returns it for every known ID.
type countingStore struct {
	known     map[string]bool
	startpage *models.Startpage
	calls     int
}

func (s *countingStore) NewStartpage(*models.Startpage) (string, error) {
	s.calls++
	return "", errors.New("not supported")
}

func (s *countingStore) GetStartpage(id string) (*models.Startpage, error) {
	s.calls++
	if !s.known[id] {
		return nil, errors.New("startpage not found")
	}
	if s.startpage != nil {
		return s.startpage, nil
	}
	return &models.Startpage{ID: id, Name: "Known"}, nil
}

func (s *countingStore) UpdateStartpage(id string, startpage *models.Startpage) (*models.Startpage, error) {
	s.calls++
	return startpage, nil
}

func (s *countingStore) RemoveStartpage(id string) (*models.Startpage, error) {
	s.calls++
	return &models.Startpage{ID: id}, nil
}

func newCountingStartpageServer(t *testing.T, store *countingStore) *httptest.Server {
	t.Helper()
	useDefaultConfig(t)
	service := services.NewStartpageService(store, log.New())
	server := httptest.NewServer(handlers.NewStartpageResource(service).StartpageRoutes())
	t.Cleanup(server.Close)
	return server
}

// plan.md block 5: a startpageID from the URL never goes unchecked to the store,
// which builds a file path from it.
func TestStartpageID_Invalid_NotFoundWithoutCallingTheStore(t *testing.T) {
	invalidIDs := map[string]string{
		"dot dot":                    "..",
		"encoded path traversal":     "%2e%2e%2fx",
		"200 characters":             strings.Repeat("a", 200),
		"special characters":         "abcdefghij$klmnopqrst",
		"21 characters with a space": "abcdefghij%20lmnopqrst",
	}

	for name, id := range invalidIDs {
		for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
			t.Run(name+" "+method, func(t *testing.T) {
				store := &countingStore{}
				server := newCountingStartpageServer(t, store)

				resp := do(t, method, server.URL+"/"+id, `{"name":"x"}`, nil)

				if resp.StatusCode != http.StatusNotFound {
					t.Errorf("%s status = %d, want %d", method, resp.StatusCode, http.StatusNotFound)
				}
				if store.calls != 0 {
					t.Errorf("store calls = %d, want 0", store.calls)
				}
			})
		}
	}
}

// Counter-check: valid nanoid IDs (21 characters from A-Za-z0-9_-) work as before,
// including the sample IDs of the memory store.
func TestStartpageID_ValidNanoid_IsLoadedFromTheStore(t *testing.T) {
	validIDs := []string{
		"108ZTGB77K09P4QJfu4vG",
		"r1NqSpS1C0z3cMHyzX-Y5",
		"NmcvYTdRozUDNpbjAxFTO",
		"3OG1X_GuRS_TrCcWb5YjK",
		"Qq4EF6MaSKaYZpEldtLTn",
	}

	for _, id := range validIDs {
		t.Run(id, func(t *testing.T) {
			store := &countingStore{known: map[string]bool{id: true}}
			server := newCountingStartpageServer(t, store)

			var got models.Startpage
			resp := do(t, http.MethodGet, server.URL+"/"+id, "", &got)

			if resp.StatusCode != http.StatusOK {
				t.Fatalf("GET status = %d, want %d", resp.StatusCode, http.StatusOK)
			}
			if got.ID != id || store.calls != 1 {
				t.Errorf("got ID %q after %d store calls, want %q after 1", got.ID, store.calls, id)
			}
		})
	}
}
