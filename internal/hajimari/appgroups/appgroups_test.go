package appgroups

import (
	"reflect"
	"testing"

	"github.com/BlauerFasan/hajimari/internal/models"
)

func TestAdd_GroupsInOrderOfFirstAppearance(t *testing.T) {
	var groups []models.AppGroup
	groups = Add(groups, "media", models.App{Name: "jellyfin"})
	groups = Add(groups, "home", models.App{Name: "homeassistant"})
	groups = Add(groups, "media", models.App{Name: "sonarr"})

	want := []models.AppGroup{
		{Group: "media", Apps: []models.App{{Name: "jellyfin"}, {Name: "sonarr"}}},
		{Group: "home", Apps: []models.App{{Name: "homeassistant"}}},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Errorf("groups = %+v, want %+v", groups, want)
	}
}
