// Package httprouteapps turns Gateway API HTTPRoutes into hajimari apps, with
// the same hajimari.io annotations and filters as for Ingresses.
package httprouteapps

import (
	"github.com/toboshii/hajimari/internal/config"
	"github.com/toboshii/hajimari/internal/hajimari/appgroups"
	"github.com/toboshii/hajimari/internal/hajimari/filters"
	"github.com/toboshii/hajimari/internal/kube/lists/httproutes"
	"github.com/toboshii/hajimari/internal/models"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/dynamic"
)

// List is used for listing hajimari apps from HTTPRoutes
type List struct {
	appConfig config.Config
	err       error // Used for forwarding errors
	items     []models.AppGroup
	dynClient dynamic.Interface
}

// NewList creates a new instance of the apps lister
func NewList(dynClient dynamic.Interface, appConfig config.Config) *List {
	return &List{
		appConfig: appConfig,
		dynClient: dynClient,
	}
}

// Populate fills the list with the apps from the HTTPRoutes in the given namespaces
func (al *List) Populate(namespaces ...string) *List {
	routes, err := httproutes.NewList(al.dynClient).Populate(namespaces...).Get()
	al.err = err

	for _, route := range routes {
		if !filters.ByEnableAnnotation(route.GetAnnotations(), al.appConfig) {
			continue
		}
		if len(al.appConfig.InstanceName) != 0 && !filters.ByInstanceAnnotation(route.GetAnnotations(), al.appConfig) {
			continue
		}
		al.items = appgroups.Add(al.items, route.GetNamespace(), models.App{
			Name: route.GetName(),
			URL:  routeURL(route),
		})
	}

	return al
}

// routeURL returns the URL of the route from its first hostname.
// https:// is the default of decision C, the listener of the Gateway decides from the next test on.
func routeURL(route unstructured.Unstructured) string {
	hostnames, _, _ := unstructured.NestedStringSlice(route.Object, "spec", "hostnames")
	if len(hostnames) == 0 {
		return ""
	}
	return "https://" + hostnames[0]
}

// Get returns the apps currently present in List
func (al *List) Get() ([]models.AppGroup, error) {
	return al.items, al.err
}
