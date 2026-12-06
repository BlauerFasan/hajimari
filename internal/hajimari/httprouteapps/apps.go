// Package httprouteapps turns Gateway API HTTPRoutes into hajimari apps, with
// the same hajimari.io annotations and filters as for Ingresses.
package httprouteapps

import (
	"context"
	"strings"

	"github.com/sirupsen/logrus"
	"github.com/toboshii/hajimari/internal/annotations"
	"github.com/toboshii/hajimari/internal/config"
	"github.com/toboshii/hajimari/internal/hajimari/appgroups"
	"github.com/toboshii/hajimari/internal/hajimari/filters"
	"github.com/toboshii/hajimari/internal/kube/lists/httproutes"
	"github.com/toboshii/hajimari/internal/kube/wrappers"
	"github.com/toboshii/hajimari/internal/models"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/dynamic"
)

// List is used for listing hajimari apps from HTTPRoutes
type List struct {
	appConfig config.Config
	logger    *logrus.Logger
	err       error // Used for forwarding errors
	items     []models.AppGroup
	dynClient dynamic.Interface
}

// NewList creates a new instance of the apps lister
func NewList(dynClient dynamic.Interface, appConfig config.Config, logger *logrus.Logger) *List {
	return &List{
		appConfig: appConfig,
		logger:    logger,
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
			URL:  al.routeURL(route),
		})
	}

	return al
}

// routeURL returns hajimari.io/url if set, otherwise the URL of the route from its first hostname, with the
// scheme of the listener its first parentRef points to (decision C).
func (al *List) routeURL(route unstructured.Unstructured) string {
	if urlFromAnnotation := route.GetAnnotations()[annotations.HajimariURLAnnotation]; urlFromAnnotation != "" {
		return wrappers.URLFromAnnotation(urlFromAnnotation)
	}
	hostnames, _, _ := unstructured.NestedStringSlice(route.Object, "spec", "hostnames")
	if len(hostnames) == 0 {
		return ""
	}
	return al.scheme(route, hostnames[0]) + hostnames[0] + firstPath(route)
}

// firstPath returns the path of the first match of the first rule without a
// trailing slash, as for Ingresses. Empty if the rule has no matches.
func firstPath(route unstructured.Unstructured) string {
	rules, _, _ := unstructured.NestedSlice(route.Object, "spec", "rules")
	if len(rules) == 0 {
		return ""
	}
	rule, _ := rules[0].(map[string]any)
	matches, _, _ := unstructured.NestedSlice(rule, "matches")
	if len(matches) == 0 {
		return ""
	}
	match, _ := matches[0].(map[string]any)
	path, _, _ := unstructured.NestedString(match, "path", "value")
	return strings.TrimRight(path, "/")
}

// scheme returns the scheme for hostname from the listeners of the Gateway of the
// first parentRef. With sectionName the listener of that name decides (decision C),
// without sectionName the listeners for hostname (decision H): https:// if one of
// them is HTTPS, otherwise http://. If nothing can be found: https://.
func (al *List) scheme(route unstructured.Unstructured, hostname string) string {
	parentRefs, _, _ := unstructured.NestedSlice(route.Object, "spec", "parentRefs")
	if len(parentRefs) == 0 {
		return "https://"
	}
	parentRef, _ := parentRefs[0].(map[string]any)
	name, _, _ := unstructured.NestedString(parentRef, "name")
	namespace, _, _ := unstructured.NestedString(parentRef, "namespace")
	if namespace == "" {
		// As in the Gateway API: without namespace the Gateway is in the namespace of the route
		namespace = route.GetNamespace()
	}
	sectionName, _, _ := unstructured.NestedString(parentRef, "sectionName")

	gateway, err := al.dynClient.Resource(httproutes.GatewayResource).Namespace(namespace).
		Get(context.Background(), name, metav1.GetOptions{})
	if err != nil {
		al.logger.Warnf("HTTPRoute %s/%s: cannot read Gateway %s/%s, using https://: %v",
			route.GetNamespace(), route.GetName(), namespace, name, err)
		return "https://"
	}
	listeners, _, _ := unstructured.NestedSlice(gateway.Object, "spec", "listeners")
	if sectionName == "" {
		scheme, found := schemeForHostname(listeners, hostname)
		if !found {
			al.logger.Warnf("HTTPRoute %s/%s: Gateway %s/%s has no listener for hostname %q, using https://",
				route.GetNamespace(), route.GetName(), namespace, name, hostname)
		}
		return scheme
	}
	for _, l := range listeners {
		listener, _ := l.(map[string]any)
		listenerName, _, _ := unstructured.NestedString(listener, "name")
		protocol, _, _ := unstructured.NestedString(listener, "protocol")
		if listenerName == sectionName {
			if protocol == "HTTP" {
				return "http://"
			}
			return "https://"
		}
	}
	al.logger.Warnf("HTTPRoute %s/%s: Gateway %s/%s has no listener %q, using https://",
		route.GetNamespace(), route.GetName(), namespace, name, sectionName)
	return "https://"
}

// schemeForHostname returns https:// if one of the listeners for hostname is HTTPS,
// http:// if they are all HTTP (decision H). found is false if no listener is for
// hostname, the scheme is then https://.
func schemeForHostname(listeners []any, hostname string) (scheme string, found bool) {
	matched := false
	for _, l := range listeners {
		listener, _ := l.(map[string]any)
		listenerHostname, _, _ := unstructured.NestedString(listener, "hostname")
		protocol, _, _ := unstructured.NestedString(listener, "protocol")
		if !hostnameMatches(listenerHostname, hostname) {
			continue
		}
		if protocol == "HTTPS" {
			return "https://", true
		}
		matched = true
	}
	if matched {
		return "http://", true
	}
	return "https://", false
}

// Get returns the apps currently present in List
func (al *List) Get() ([]models.AppGroup, error) {
	return al.items, al.err
}

// hostnameMatches reports whether a listener with listenerHostname accepts hostname:
// a listener without hostname accepts every name, otherwise the same name, or a
// wildcard *.example any name with at least one more label in front (c.example,
// not example), as in the Gateway API.
func hostnameMatches(listenerHostname, hostname string) bool {
	if listenerHostname == "" {
		return true
	}
	if strings.HasPrefix(listenerHostname, "*") {
		// ".example": the dot requires at least one more label in front
		return strings.HasSuffix(hostname, listenerHostname[1:])
	}
	return listenerHostname == hostname
}
