// Package filters decides from the hajimari.io annotations of a resource
// whether it appears as an app. It works on the annotations alone, so every
// source of apps (Ingress, HTTPRoute) applies the same rules.
package filters

import (
	"github.com/BlauerFasan/hajimari/internal/annotations"
	"github.com/BlauerFasan/hajimari/internal/config"
	"github.com/BlauerFasan/hajimari/internal/util/strings"
)

// ByEnableAnnotation reports whether a resource with the given annotations is
// enabled: with DefaultEnable all except "false", otherwise only "true".
func ByEnableAnnotation(resourceAnnotations map[string]string, appConfig config.Config) bool {
	if appConfig.DefaultEnable {
		if val, ok := resourceAnnotations[annotations.HajimariEnableAnnotation]; ok {
			// Has Hajimari annotation and is disabled
			if val == "false" {
				return false
			}
		}
		return true
	} else {
		if val, ok := resourceAnnotations[annotations.HajimariEnableAnnotation]; ok {
			// Has Hajimari annotation and is enabled
			if val == "true" {
				return true
			}
		}
		return false
	}
}

// ByInstanceAnnotation reports whether the comma-separated instance annotation
// contains the configured instance name.
func ByInstanceAnnotation(resourceAnnotations map[string]string, appConfig config.Config) bool {
	if val, ok := resourceAnnotations[annotations.HajimariInstanceAnnotation]; ok {
		return strings.ContainsBetweenDelimiter(val, appConfig.InstanceName, ",")
	}
	return false
}
