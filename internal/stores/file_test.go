package stores_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BlauerFasan/hajimari/internal/stores"
)

// testdata/startpage.yaml was written by the file store of today's code.
// Start pages saved in /data must stay readable after an update (AGENTS.md).
const sampleID = "xKC9KfPbT8idWz4Jz1ltx"

func TestFileStore_SampleInTodaysFormat_IsReadAndWrittenBackUnchanged(t *testing.T) {
	want, err := os.ReadFile("testdata/startpage.yaml")
	if err != nil {
		t.Fatalf("read sample: %v", err)
	}
	dataDir := t.TempDir()
	path := filepath.Join(dataDir, sampleID+".yaml")
	if err := os.WriteFile(path, want, 0o600); err != nil {
		t.Fatalf("write sample to data directory: %v", err)
	}
	store := stores.NewFileStore(dataDir)

	startpage, err := store.GetStartpage(sampleID)
	if err != nil {
		t.Fatalf("GetStartpage() error = %v", err)
	}
	if startpage.Name != "Sample" || len(startpage.Bookmarks) != 1 {
		t.Fatalf("GetStartpage() = name %q with %d bookmark groups, want name %q with 1", startpage.Name, len(startpage.Bookmarks), "Sample")
	}
	if _, err := store.UpdateStartpage(sampleID, startpage); err != nil {
		t.Fatalf("UpdateStartpage() error = %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read written file: %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("written file differs from the sample\n--- got\n%s\n--- want\n%s", got, want)
	}
}
