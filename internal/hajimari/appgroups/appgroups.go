// Package appgroups sorts apps into their groups, shared by all sources of apps.
package appgroups

import "github.com/BlauerFasan/hajimari/internal/models"

// Add appends app to the group named group and returns the groups. A group
// that does not exist yet is appended at the end, so the groups keep the order
// of their first appearance. Group names are compared case-sensitively.
func Add(groups []models.AppGroup, group string, app models.App) []models.AppGroup {
	for i := range groups {
		if groups[i].Group == group {
			groups[i].Apps = append(groups[i].Apps, app)
			return groups
		}
	}
	return append(groups, models.AppGroup{Group: group, Apps: []models.App{app}})
}
