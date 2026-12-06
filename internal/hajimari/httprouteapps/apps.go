// Package httprouteapps turns Gateway API HTTPRoutes into hajimari apps, with
// the same hajimari.io annotations and filters as for Ingresses.
package httprouteapps

import (
	"context"
	"math"
	"strings"

	"github.com/BlauerFasan/hajimari/internal/annotations"
	"github.com/BlauerFasan/hajimari/internal/config"
	"github.com/BlauerFasan/hajimari/internal/hajimari/appgroups"
	"github.com/BlauerFasan/hajimari/internal/hajimari/filters"
	"github.com/BlauerFasan/hajimari/internal/kube/lists/httproutes"
	"github.com/BlauerFasan/hajimari/internal/kube/util"
	"github.com/BlauerFasan/hajimari/internal/kube/wrappers"
	"github.com/BlauerFasan/hajimari/internal/models"
	"github.com/sirupsen/logrus"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
)

// List is used for listing hajimari apps from HTTPRoutes
type List struct {
	appConfig  config.Config
	logger     *logrus.Logger
	kubeClient kubernetes.Interface
	err        error // Used for forwarding errors
	items      []models.AppGroup
	dynClient  dynamic.Interface
}

// NewList creates a new instance of the apps lister
func NewList(kubeClient kubernetes.Interface, dynClient dynamic.Interface, appConfig config.Config, logger *logrus.Logger) *List {
	return &List{
		appConfig:  appConfig,
		logger:     logger,
		kubeClient: kubeClient,
		dynClient:  dynClient,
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
		wrapper := wrappers.NewResourceWrapper(&route)
		app := models.App{
			Name:        wrapper.GetName(),
			Icon:        wrapper.GetAnnotationValue(annotations.HajimariIconAnnotation),
			URL:         al.routeURL(route),
			Info:        wrapper.GetInfo(),
			TargetBlank: wrapper.GetTargetBlank(),
		}
		// Without a counting backendRef there is nothing to look up (for example a redirect)
		if serviceNames := backendServiceNames(route); wrapper.GetStatusCheckEnabled() && len(serviceNames) > 0 {
			replicaStatus := util.NewReplicaStatusGetter(al.kubeClient).
				GetEndpointStatuses(route.GetNamespace(), serviceNames...)
			if replicaStatus.GetReplicas() != 0 {
				app.Replicas = models.ReplicaInfo{
					Total:     replicaStatus.GetReplicas(),
					Available: replicaStatus.GetAvailableReplicas(),
					PctReady:  math.Round(replicaStatus.GetRatio() * 100),
				}
			}
		}
		al.items = appgroups.Add(al.items, wrapper.GetGroup(), app)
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
		return al.urlFromListener(route)
	}
	return al.scheme(route, hostnames[0]) + hostnames[0] + firstPath(route)
}

// urlFromListener returns the URL of a route without hostnames from the listener
// named by its sectionName: its scheme and hostname, if the hostname is set and not
// a wildcard. Otherwise the URL is empty.
func (al *List) urlFromListener(route unstructured.Unstructured) string {
	gateway, ok := al.gatewayOf(route)
	if !ok || gateway.sectionName == "" {
		return ""
	}
	listener, ok := al.sectionListener(route, gateway)
	if !ok {
		return ""
	}
	hostname, _, _ := unstructured.NestedString(listener, "hostname")
	if hostname == "" || strings.HasPrefix(hostname, "*") {
		return ""
	}
	return listenerScheme(listener) + hostname + firstPath(route)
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
	gateway, ok := al.gatewayOf(route)
	if !ok {
		return "https://"
	}
	if gateway.sectionName == "" {
		scheme, found := schemeForHostname(gateway.listeners, hostname)
		if !found {
			al.logger.Warnf("HTTPRoute %s/%s: Gateway %s has no listener for hostname %q, using https://",
				route.GetNamespace(), route.GetName(), gateway.ref, hostname)
		}
		return scheme
	}
	listener, ok := al.sectionListener(route, gateway)
	if !ok {
		return "https://"
	}
	return listenerScheme(listener)
}

// listenerScheme returns http:// for a listener with the protocol HTTP, otherwise https://.
func listenerScheme(listener map[string]any) string {
	if protocol, _, _ := unstructured.NestedString(listener, "protocol"); protocol == "HTTP" {
		return "http://"
	}
	return "https://"
}

// parentGateway is the Gateway of the first parentRef of a route, as far as the URL needs it.
type parentGateway struct {
	ref         string // namespace/name, for log messages
	sectionName string // empty if the parentRef has none
	listeners   []any
}

// gatewayOf reads the Gateway of the first parentRef of the route. ok is false if the
// route has no parentRef or the Gateway cannot be read, the latter with a warning.
func (al *List) gatewayOf(route unstructured.Unstructured) (gateway parentGateway, ok bool) {
	parentRefs, _, _ := unstructured.NestedSlice(route.Object, "spec", "parentRefs")
	if len(parentRefs) == 0 {
		return parentGateway{}, false
	}
	parentRef, _ := parentRefs[0].(map[string]any)
	name, _, _ := unstructured.NestedString(parentRef, "name")
	namespace, _, _ := unstructured.NestedString(parentRef, "namespace")
	if namespace == "" {
		// As in the Gateway API: without namespace the Gateway is in the namespace of the route
		namespace = route.GetNamespace()
	}
	sectionName, _, _ := unstructured.NestedString(parentRef, "sectionName")

	object, err := al.dynClient.Resource(httproutes.GatewayResource).Namespace(namespace).
		Get(context.Background(), name, metav1.GetOptions{})
	if err != nil {
		al.logger.Warnf("HTTPRoute %s/%s: cannot read Gateway %s/%s, using https://: %v",
			route.GetNamespace(), route.GetName(), namespace, name, err)
		return parentGateway{}, false
	}
	listeners, _, _ := unstructured.NestedSlice(object.Object, "spec", "listeners")
	return parentGateway{ref: namespace + "/" + name, sectionName: sectionName, listeners: listeners}, true
}

// sectionListener returns the listener named by the sectionName of the parentRef.
// ok is false with a warning if the Gateway has no such listener.
func (al *List) sectionListener(route unstructured.Unstructured, gateway parentGateway) (listener map[string]any, ok bool) {
	for _, l := range gateway.listeners {
		listener, _ := l.(map[string]any)
		if name, _, _ := unstructured.NestedString(listener, "name"); name == gateway.sectionName {
			return listener, true
		}
	}
	al.logger.Warnf("HTTPRoute %s/%s: Gateway %s has no listener %q, using https://",
		route.GetNamespace(), route.GetName(), gateway.ref, gateway.sectionName)
	return nil, false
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

// backendServiceNames returns the names of the backendRefs of all rules of the route
// that point to a Service in the namespace of the route. Other backendRefs do not
// count for the status. Defaults as in the Gateway API: group "" (core), kind
// Service, namespace of the route.
func backendServiceNames(route unstructured.Unstructured) []string {
	serviceNames := []string{}
	rules, _, _ := unstructured.NestedSlice(route.Object, "spec", "rules")
	for _, r := range rules {
		rule, _ := r.(map[string]any)
		backendRefs, _, _ := unstructured.NestedSlice(rule, "backendRefs")
		for _, b := range backendRefs {
			backendRef, _ := b.(map[string]any)
			group, _, _ := unstructured.NestedString(backendRef, "group")
			kind, found, _ := unstructured.NestedString(backendRef, "kind")
			if !found {
				kind = "Service"
			}
			namespace, _, _ := unstructured.NestedString(backendRef, "namespace")
			if group != "" || kind != "Service" || (namespace != "" && namespace != route.GetNamespace()) {
				continue
			}
			if name, _, _ := unstructured.NestedString(backendRef, "name"); name != "" {
				serviceNames = append(serviceNames, name)
			}
		}
	}
	return serviceNames
}
