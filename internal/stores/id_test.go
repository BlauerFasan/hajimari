package stores_test

import (
	"regexp"
	"testing"

	"github.com/BlauerFasan/hajimari/internal/models"
	"github.com/BlauerFasan/hajimari/internal/stores"
)

// plan.md block 13: new start pages get IDs in the format the handlers accept
// (internal/handlers/startpage.go, startpageIDPattern), so the update of
// github.com/matoous/go-nanoid/v2 shows a change of length or alphabet.
var startpageIDFormat = regexp.MustCompile(`^[A-Za-z0-9_-]{21}$`)

func TestNewStartpage_IDsHave21CharactersFromTheNanoidAlphabet(t *testing.T) {
	for name, store := range map[string]stores.StartpageStore{
		"memory": stores.NewMemoryStore(),
		"file":   stores.NewFileStore(t.TempDir()),
	} {
		t.Run(name, func(t *testing.T) {
			seen := map[string]bool{}
			for i := 0; i < 200; i++ {
				id, err := store.NewStartpage(&models.Startpage{Name: "id test"})
				if err != nil {
					t.Fatalf("NewStartpage: %v", err)
				}
				if !startpageIDFormat.MatchString(id) {
					t.Fatalf("ID %q does not match %s", id, startpageIDFormat)
				}
				if seen[id] {
					t.Fatalf("ID %q was created twice", id)
				}
				seen[id] = true
			}
		})
	}
}
