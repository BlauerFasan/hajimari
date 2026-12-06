package httprouteapps

import (
	"errors"
	"strings"
	"testing"

	"github.com/BlauerFasan/hajimari/internal/annotations"
	"github.com/BlauerFasan/hajimari/internal/config"
	"github.com/BlauerFasan/hajimari/internal/models"
	"github.com/BlauerFasan/hajimari/internal/util/pointer"
	"github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
	discoveryv1 "k8s.io/api/discovery/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

const testNamespace = "default"

// Spelled out instead of httproutes.Resource, so a wrong resource in the code fails the test.
var httpRouteResource = schema.GroupVersionResource{
	Group:    "gateway.networking.k8s.io",
	Version:  "v1",
	Resource: "httproutes",
}

// newSampleRoute returns the sample route of plan.md block 7 named name in
// testNamespace: hostname angou.example, parentRef to Gateway envoy-external
// in namespace network with sectionName https, rule with PathPrefix /,
// backendRef to service vaultwarden.
func newSampleRoute(name string, routeAnnotations map[string]string) *unstructured.Unstructured {
	metadata := map[string]any{
		"name":      name,
		"namespace": testNamespace,
	}
	if routeAnnotations != nil {
		values := make(map[string]any, len(routeAnnotations))
		for k, v := range routeAnnotations {
			values[k] = v
		}
		metadata["annotations"] = values
	}
	return &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "gateway.networking.k8s.io/v1",
		"kind":       "HTTPRoute",
		"metadata":   metadata,
		"spec": map[string]any{
			"hostnames": []any{"angou.example"},
			"parentRefs": []any{map[string]any{
				"name":        "envoy-external",
				"namespace":   "network",
				"sectionName": "https",
			}},
			"rules": []any{map[string]any{
				"matches": []any{map[string]any{
					"path": map[string]any{"type": "PathPrefix", "value": "/"},
				}},
				"backendRefs": []any{map[string]any{
					"name": "vaultwarden",
					"port": int64(80),
				}},
			}},
		},
	}}
}

var gatewayResource = schema.GroupVersionResource{
	Group:    "gateway.networking.k8s.io",
	Version:  "v1",
	Resource: "gateways",
}

// listener is a listener of a Gateway: name, protocol and hostname (empty for none).
type listener struct {
	name, protocol, hostname string
}

// newGateway returns the Gateway name in namespace with the given listeners.
func newGateway(namespace, name string, listeners ...listener) *unstructured.Unstructured {
	var values []any
	for _, l := range listeners {
		value := map[string]any{"name": l.name, "protocol": l.protocol, "port": int64(443)}
		if l.hostname != "" {
			value["hostname"] = l.hostname
		}
		values = append(values, value)
	}
	return &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "gateway.networking.k8s.io/v1",
		"kind":       "Gateway",
		"metadata":   map[string]any{"name": name, "namespace": namespace},
		"spec": map[string]any{
			"gatewayClassName": "envoy",
			"listeners":        values,
		},
	}}
}

// listApps lists the apps from the given objects through the public interface of the package.
func listApps(t *testing.T, appConfig config.Config, objects ...runtime.Object) []models.App {
	t.Helper()
	logger, _ := logtest.NewNullLogger()
	return listAppsWithLogger(t, appConfig, logger, objects...)
}

// listAppsWithLogger is listApps with the logger the list writes to.
func listAppsWithLogger(t *testing.T, appConfig config.Config, logger *logrus.Logger, objects ...runtime.Object) []models.App {
	t.Helper()
	var kubeObjects, dynamicObjects []runtime.Object
	for _, object := range objects {
		if _, ok := object.(*discoveryv1.EndpointSlice); ok {
			kubeObjects = append(kubeObjects, object)
		} else {
			dynamicObjects = append(dynamicObjects, object)
		}
	}
	return listAppsFromClient(t, fake.NewSimpleClientset(kubeObjects...), newFakeClient(t, dynamicObjects...), appConfig, logger)
}

// newFakeClient returns a dynamic fake client with the given HTTPRoutes and Gateways.
func newFakeClient(t *testing.T, objects ...runtime.Object) *dynamicfake.FakeDynamicClient {
	t.Helper()
	// The fake client guesses the resource from the kind and turns Gateway into
	// "gatewaies". Gateways are therefore added under their real resource.
	var routes, gateways []runtime.Object
	for _, object := range objects {
		if object.GetObjectKind().GroupVersionKind().Kind == "Gateway" {
			gateways = append(gateways, object)
		} else {
			routes = append(routes, object)
		}
	}
	client := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{
			httpRouteResource: "HTTPRouteList",
			gatewayResource:   "GatewayList",
		},
		routes...,
	)
	for _, gateway := range gateways {
		namespace := gateway.(*unstructured.Unstructured).GetNamespace()
		if err := client.Tracker().Create(gatewayResource, gateway, namespace); err != nil {
			t.Fatalf("add gateway: %v", err)
		}
	}
	return client
}

// listAppsFromClient lists the apps through the public interface of the package and
// returns them across all groups.
func listAppsFromClient(t *testing.T, kubeClient kubernetes.Interface, client *dynamicfake.FakeDynamicClient, appConfig config.Config, logger *logrus.Logger) []models.App {
	t.Helper()
	groups, err := NewList(kubeClient, client, appConfig, logger).Populate(testNamespace).Get()
	if err != nil {
		t.Fatalf("list apps: %v", err)
	}
	var apps []models.App
	for _, group := range groups {
		apps = append(apps, group.Apps...)
	}
	return apps
}

func appNames(apps []models.App) []string {
	var names []string
	for _, app := range apps {
		names = append(names, app.Name)
	}
	return names
}

func TestDefaultEnableFalse_RouteWithEnableAnnotationTrue_IsShown(t *testing.T) {
	appConfig := config.Config{DefaultEnable: false}

	names := appNames(listApps(t, appConfig,
		newSampleRoute("vaultwarden", map[string]string{annotations.HajimariEnableAnnotation: "true"}),
		// Counter-check: without the annotation a route does not appear.
		newSampleRoute("hidden", nil),
	))

	if len(names) != 1 || names[0] != "vaultwarden" {
		t.Errorf("apps = %v, want [vaultwarden]", names)
	}
}

func TestDefaultEnableTrue_RouteWithoutEnableAnnotation_IsShown(t *testing.T) {
	names := appNames(listApps(t, config.Config{DefaultEnable: true}, newSampleRoute("vaultwarden", nil)))

	if len(names) != 1 || names[0] != "vaultwarden" {
		t.Errorf("apps = %v, want [vaultwarden]", names)
	}
}

func TestDefaultEnableTrue_EnableAnnotationFalse_IsNotShown(t *testing.T) {
	names := appNames(listApps(t, config.Config{DefaultEnable: true}, newSampleRoute("vaultwarden", map[string]string{
		annotations.HajimariEnableAnnotation: "false",
	})))

	if len(names) != 0 {
		t.Errorf("apps = %v, want none", names)
	}
}

// Same cases as TestInstanceName_FiltersByInstanceAnnotation for Ingresses (block 4).
func TestInstanceName_FiltersByInstanceAnnotation(t *testing.T) {
	tests := []struct {
		name        string
		annotations map[string]string
		wantShown   bool
	}{
		{"instance listed among others", map[string]string{annotations.HajimariInstanceAnnotation: "a,b"}, true},
		{"only another instance", map[string]string{annotations.HajimariInstanceAnnotation: "b"}, false},
		{"without instance annotation", nil, false},
		// Counter-check: the whole entry must match, a substring is not enough.
		{"instance only as substring", map[string]string{annotations.HajimariInstanceAnnotation: "ab"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// DefaultEnable true, so that only the instance filter decides.
			appConfig := config.Config{DefaultEnable: true, InstanceName: "a"}

			names := appNames(listApps(t, appConfig, newSampleRoute("vaultwarden", tt.annotations)))

			shown := len(names) == 1 && names[0] == "vaultwarden"
			if shown != tt.wantShown || len(names) > 1 {
				t.Errorf("apps = %v, want shown = %v", names, tt.wantShown)
			}
		})
	}
}

// plan.md block 7, decision C: the scheme comes from the listener the parentRef points to.
func TestURL_SampleRoute_ListenerHTTPS(t *testing.T) {
	apps := listApps(t, config.Config{DefaultEnable: true},
		newSampleRoute("vaultwarden", nil),
		newGateway("network", "envoy-external", listener{name: "https", protocol: "HTTPS"}),
	)
	if len(apps) != 1 {
		t.Fatalf("apps = %+v, want one app", apps)
	}

	if got, want := apps[0].URL, "https://angou.example"; got != want {
		t.Errorf("URL = %q, want %q", got, want)
	}
}

func TestURL_ListenerHTTP(t *testing.T) {
	apps := listApps(t, config.Config{DefaultEnable: true},
		newSampleRoute("vaultwarden", nil),
		newGateway("network", "envoy-external", listener{name: "https", protocol: "HTTP"}),
	)
	if len(apps) != 1 {
		t.Fatalf("apps = %+v, want one app", apps)
	}

	if got := apps[0].URL; !strings.HasPrefix(got, "http://") {
		t.Errorf("URL = %q, want it to start with http://", got)
	}
}

func TestURL_PathOfTheFirstRule(t *testing.T) {
	tests := []struct {
		name string
		// rules replaces spec.rules of the sample route.
		rules   []any
		wantURL string
	}{
		{
			name: "first path PathPrefix /app/, trailing slash removed",
			rules: []any{map[string]any{
				"matches": []any{map[string]any{"path": map[string]any{"type": "PathPrefix", "value": "/app/"}}},
			}},
			wantURL: "https://angou.example/app",
		},
		{
			name:    "rule without matches",
			rules:   []any{map[string]any{"backendRefs": []any{map[string]any{"name": "vaultwarden"}}}},
			wantURL: "https://angou.example",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			route := newSampleRoute("vaultwarden", nil)
			if err := unstructured.SetNestedSlice(route.Object, tt.rules, "spec", "rules"); err != nil {
				t.Fatalf("set rules: %v", err)
			}

			apps := listApps(t, config.Config{DefaultEnable: true},
				route,
				newGateway("network", "envoy-external", listener{name: "https", protocol: "HTTPS"}),
			)
			if len(apps) != 1 {
				t.Fatalf("apps = %+v, want one app", apps)
			}

			if got := apps[0].URL; got != tt.wantURL {
				t.Errorf("URL = %q, want %q", got, tt.wantURL)
			}
		})
	}
}

// Without namespace in the parentRef the Gateway is in the namespace of the route.
// The listener has the protocol HTTP, so the URL shows whether the Gateway was found
// (https:// would be the default for a Gateway that cannot be read).
func TestURL_ParentRefWithoutNamespace_GatewayInNamespaceOfRoute(t *testing.T) {
	route := newSampleRoute("vaultwarden", nil)
	unstructured.RemoveNestedField(route.Object, "spec", "parentRefs")
	if err := unstructured.SetNestedSlice(route.Object, []any{map[string]any{
		"name":        "envoy-internal",
		"sectionName": "http",
	}}, "spec", "parentRefs"); err != nil {
		t.Fatalf("set parentRefs: %v", err)
	}

	apps := listApps(t, config.Config{DefaultEnable: true},
		route,
		newGateway(testNamespace, "envoy-internal", listener{name: "http", protocol: "HTTP"}),
	)
	if len(apps) != 1 {
		t.Fatalf("apps = %+v, want one app", apps)
	}

	if got, want := apps[0].URL, "http://angou.example"; got != want {
		t.Errorf("URL = %q, want %q", got, want)
	}
}

// warningMessages returns the messages of all entries at level warning.
func warningMessages(hook *logtest.Hook) []string {
	var messages []string
	for _, entry := range hook.AllEntries() {
		if entry.Level == logrus.WarnLevel {
			messages = append(messages, entry.Message)
		}
	}
	return messages
}

// hasWarningWithAll reports whether one warning contains all parts.
func hasWarningWithAll(hook *logtest.Hook, parts []string) bool {
	for _, message := range warningMessages(hook) {
		all := true
		for _, part := range parts {
			all = all && strings.Contains(message, part)
		}
		if all {
			return true
		}
	}
	return false
}

// Decision C: a sectionName the Gateway does not have gives https:// with a warning.
func TestURL_SectionNameNotInGateway_HTTPSWithWarning(t *testing.T) {
	logger, hook := logtest.NewNullLogger()

	apps := listAppsWithLogger(t, config.Config{DefaultEnable: true}, logger,
		// The sample route points to sectionName https, the Gateway only has http.
		newSampleRoute("vaultwarden", nil),
		newGateway("network", "envoy-external", listener{name: "http", protocol: "HTTP"}),
	)
	if len(apps) != 1 {
		t.Fatalf("apps = %+v, want one app", apps)
	}

	if got, want := apps[0].URL, "https://angou.example"; got != want {
		t.Errorf("URL = %q, want %q", got, want)
	}
	want := []string{"vaultwarden", "network/envoy-external", `"https"`}
	if !hasWarningWithAll(hook, want) {
		t.Errorf("warnings = %q, want one with %q", warningMessages(hook), want)
	}
}

// newRouteWithoutSectionName returns the sample route with the given hostnames and a
// parentRef to Gateway envoy-mixed in namespace network without sectionName.
func newRouteWithoutSectionName(hostnames ...string) *unstructured.Unstructured {
	route := newSampleRoute("web", nil)
	values := make([]any, 0, len(hostnames))
	for _, hostname := range hostnames {
		values = append(values, hostname)
	}
	_ = unstructured.SetNestedSlice(route.Object, values, "spec", "hostnames")
	_ = unstructured.SetNestedSlice(route.Object, []any{map[string]any{
		"name":      "envoy-mixed",
		"namespace": "network",
	}}, "spec", "parentRefs")
	return route
}

// Decision H: without sectionName only the listeners count whose hostname matches
// the hostname of the URL.
func TestURL_WithoutSectionName_MixedGateway_ListenerOfTheHostname(t *testing.T) {
	gateway := newGateway("network", "envoy-mixed",
		listener{name: "a", protocol: "HTTP", hostname: "a.example"},
		listener{name: "b", protocol: "HTTPS", hostname: "b.example"},
	)
	tests := []struct {
		hostname, wantURL string
	}{
		{"a.example", "http://a.example"},
		{"b.example", "https://b.example"},
	}

	for _, tt := range tests {
		t.Run(tt.hostname, func(t *testing.T) {
			apps := listApps(t, config.Config{DefaultEnable: true}, newRouteWithoutSectionName(tt.hostname), gateway.DeepCopy())
			if len(apps) != 1 {
				t.Fatalf("apps = %+v, want one app", apps)
			}

			if got := apps[0].URL; got != tt.wantURL {
				t.Errorf("URL = %q, want %q", got, tt.wantURL)
			}
		})
	}
}

// Decision H: two matching listeners for the same host (typically ports 80 and 443),
// one of them HTTPS: https://.
func TestURL_WithoutSectionName_HTTPAndHTTPSForTheSameHost_HTTPS(t *testing.T) {
	apps := listApps(t, config.Config{DefaultEnable: true},
		newRouteWithoutSectionName("a.example"),
		newGateway("network", "envoy-mixed",
			listener{name: "http", protocol: "HTTP", hostname: "a.example"},
			listener{name: "https", protocol: "HTTPS", hostname: "a.example"},
		),
	)
	if len(apps) != 1 {
		t.Fatalf("apps = %+v, want one app", apps)
	}

	if got, want := apps[0].URL, "https://a.example"; got != want {
		t.Errorf("URL = %q, want %q", got, want)
	}
}

// Decision H: without sectionName and without a listener for the hostname: https:// with a warning.
func TestURL_WithoutSectionName_NoListenerForTheHostname_HTTPSWithWarning(t *testing.T) {
	logger, hook := logtest.NewNullLogger()

	apps := listAppsWithLogger(t, config.Config{DefaultEnable: true}, logger,
		newRouteWithoutSectionName("c.example"),
		newGateway("network", "envoy-mixed",
			listener{name: "a", protocol: "HTTP", hostname: "a.example"},
		),
	)
	if len(apps) != 1 {
		t.Fatalf("apps = %+v, want one app", apps)
	}

	if got, want := apps[0].URL, "https://c.example"; got != want {
		t.Errorf("URL = %q, want %q", got, want)
	}
	want := []string{"default/web", "network/envoy-mixed", `"c.example"`}
	if !hasWarningWithAll(hook, want) {
		t.Errorf("warnings = %q, want one with %q", warningMessages(hook), want)
	}
}

// Decision H: listener and URL belong to the same host. The first hostname goes into
// the URL, so only its listener counts, not the HTTPS listener of the second hostname.
func TestURL_WithoutSectionName_TwoHostnames_ListenerOfTheFirst(t *testing.T) {
	apps := listApps(t, config.Config{DefaultEnable: true},
		newRouteWithoutSectionName("a.example", "b.example"),
		newGateway("network", "envoy-mixed",
			listener{name: "a", protocol: "HTTP", hostname: "a.example"},
			listener{name: "b", protocol: "HTTPS", hostname: "b.example"},
		),
	)
	if len(apps) != 1 {
		t.Fatalf("apps = %+v, want one app", apps)
	}

	if got, want := apps[0].URL, "http://a.example"; got != want {
		t.Errorf("URL = %q, want %q", got, want)
	}
}

// Decision H: a wildcard listener *.example matches c.example. https:// alone would
// also be the default for no matching listener, so the test also checks that there
// is no warning, that is, the listener did match.
func TestURL_WithoutSectionName_WildcardListener(t *testing.T) {
	logger, hook := logtest.NewNullLogger()

	apps := listAppsWithLogger(t, config.Config{DefaultEnable: true}, logger,
		newRouteWithoutSectionName("c.example"),
		newGateway("network", "envoy-mixed",
			listener{name: "wildcard", protocol: "HTTPS", hostname: "*.example"},
		),
	)
	if len(apps) != 1 {
		t.Fatalf("apps = %+v, want one app", apps)
	}

	if got, want := apps[0].URL, "https://c.example"; got != want {
		t.Errorf("URL = %q, want %q", got, want)
	}
	if warnings := warningMessages(hook); len(warnings) != 0 {
		t.Errorf("warnings = %q, want none", warnings)
	}
}

// Counter-check: *.example needs at least one more label, it does not match example
// itself. No listener matches, so https:// with a warning (decision H).
func TestURL_WithoutSectionName_WildcardListener_NotForTheDomainItself(t *testing.T) {
	logger, hook := logtest.NewNullLogger()

	apps := listAppsWithLogger(t, config.Config{DefaultEnable: true}, logger,
		newRouteWithoutSectionName("example"),
		newGateway("network", "envoy-mixed",
			listener{name: "wildcard", protocol: "HTTP", hostname: "*.example"},
		),
	)
	if len(apps) != 1 {
		t.Fatalf("apps = %+v, want one app", apps)
	}

	if got, want := apps[0].URL, "https://example"; got != want {
		t.Errorf("URL = %q, want %q", got, want)
	}
	if want := []string{"default/web", `"example"`}; !hasWarningWithAll(hook, want) {
		t.Errorf("warnings = %q, want one with %q", warningMessages(hook), want)
	}
}

// Decision H: a listener without hostname matches every host.
func TestURL_WithoutSectionName_ListenerWithoutHostname(t *testing.T) {
	apps := listApps(t, config.Config{DefaultEnable: true},
		newRouteWithoutSectionName("d.example"),
		newGateway("network", "envoy-mixed", listener{name: "http", protocol: "HTTP"}),
	)
	if len(apps) != 1 {
		t.Fatalf("apps = %+v, want one app", apps)
	}

	if got, want := apps[0].URL, "http://d.example"; got != want {
		t.Errorf("URL = %q, want %q", got, want)
	}
}

// Decision C: if the Gateway is missing or cannot be read, the URL has https://
// and a warning names the namespace and name of the Gateway.
func TestURL_GatewayMissingOrNotReadable_HTTPSWithWarning(t *testing.T) {
	tests := []struct {
		name string
		// failGet makes reading the Gateway fail at the fake client.
		failGet bool
	}{
		{name: "Gateway missing"},
		{name: "Gateway not readable", failGet: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			objects := []runtime.Object{newSampleRoute("vaultwarden", nil)}
			if tt.failGet {
				// The Gateway exists with an HTTP listener, so http:// would show that it was read.
				objects = append(objects, newGateway("network", "envoy-external", listener{name: "https", protocol: "HTTP"}))
			}
			client := newFakeClient(t, objects...)
			if tt.failGet {
				client.PrependReactor("get", "gateways", func(k8stesting.Action) (bool, runtime.Object, error) {
					return true, nil, apierrors.NewForbidden(schema.GroupResource{Group: "gateway.networking.k8s.io", Resource: "gateways"}, "envoy-external", errors.New("no RBAC"))
				})
			}
			logger, hook := logtest.NewNullLogger()

			apps := listAppsFromClient(t, fake.NewSimpleClientset(), client, config.Config{DefaultEnable: true}, logger)
			if len(apps) != 1 {
				t.Fatalf("apps = %+v, want one app", apps)
			}

			if got, want := apps[0].URL, "https://angou.example"; got != want {
				t.Errorf("URL = %q, want %q", got, want)
			}
			if want := []string{"default/vaultwarden", "network/envoy-external"}; !hasWarningWithAll(hook, want) {
				t.Errorf("warnings = %q, want one with %q", warningMessages(hook), want)
			}
		})
	}
}

// hajimari.io/url as for Ingresses: exactly this URL, an invalid value gives an empty URL.
func TestURL_URLAnnotation(t *testing.T) {
	tests := []struct {
		name, annotation, wantURL string
	}{
		{"valid URL", "https://x.example/path", "https://x.example/path"},
		{"invalid value", "not a url", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apps := listApps(t, config.Config{DefaultEnable: true},
				newSampleRoute("vaultwarden", map[string]string{annotations.HajimariURLAnnotation: tt.annotation}),
				newGateway("network", "envoy-external", listener{name: "https", protocol: "HTTPS"}),
			)
			if len(apps) != 1 {
				t.Fatalf("apps = %+v, want one app", apps)
			}

			if got := apps[0].URL; got != tt.wantURL {
				t.Errorf("URL = %q, want %q", got, tt.wantURL)
			}
		})
	}
}

// Without hostnames in the route the hostname of the listener counts, if it is set
// and not a wildcard. Otherwise the URL is empty.
func TestURL_RouteWithoutHostnames_HostnameOfTheListener(t *testing.T) {
	tests := []struct {
		name, listenerHostname, wantURL string
	}{
		{"listener with hostname", "vault.example", "https://vault.example"},
		{"listener without hostname", "", ""},
		{"listener with wildcard hostname", "*.example", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			route := newSampleRoute("vaultwarden", nil)
			unstructured.RemoveNestedField(route.Object, "spec", "hostnames")

			apps := listApps(t, config.Config{DefaultEnable: true},
				route,
				newGateway("network", "envoy-external", listener{name: "https", protocol: "HTTPS", hostname: tt.listenerHostname}),
			)
			if len(apps) != 1 {
				t.Fatalf("apps = %+v, want one app", apps)
			}

			if got := apps[0].URL; got != tt.wantURL {
				t.Errorf("URL = %q, want %q", got, tt.wantURL)
			}
		})
	}
}

// Decided 2026-12-06: without hostnames and without sectionName no listener is
// guessed, the URL stays empty, even with a single listener that has a hostname.
func TestURL_RouteWithoutHostnamesAndSectionName_Empty(t *testing.T) {
	route := newRouteWithoutSectionName()
	unstructured.RemoveNestedField(route.Object, "spec", "hostnames")

	apps := listApps(t, config.Config{DefaultEnable: true},
		route,
		newGateway("network", "envoy-mixed", listener{name: "https", protocol: "HTTPS", hostname: "vault.example"}),
	)
	if len(apps) != 1 {
		t.Fatalf("apps = %+v, want one app", apps)
	}

	if got := apps[0].URL; got != "" {
		t.Errorf("URL = %q, want empty", got)
	}
}

// Name, group, icon, info and targetBlank from the annotations as for Ingresses.
func TestDisplay_FromAnnotations(t *testing.T) {
	t.Run("with annotations", func(t *testing.T) {
		apps := listApps(t, config.Config{DefaultEnable: true},
			newSampleRoute("vaultwarden", map[string]string{
				annotations.HajimariAppNameAnnotation:     "Vaultwarden",
				annotations.HajimariGroupAnnotation:       "Security",
				annotations.HajimariIconAnnotation:        "mdi:lock",
				annotations.HajimariInfoAnnotation:        "Passwords",
				annotations.HajimariTargetBlankAnnotation: "true",
			}),
		)
		if len(apps) != 1 {
			t.Fatalf("apps = %+v, want one app", apps)
		}
		got := apps[0]
		if got.Name != "Vaultwarden" || got.Icon != "mdi:lock" || got.Info != "Passwords" || !got.TargetBlank {
			t.Errorf("app = %+v, want name Vaultwarden, icon mdi:lock, info Passwords, targetBlank true", got)
		}
		if groups := listGroups(t, config.Config{DefaultEnable: true}, newSampleRoute("vaultwarden", map[string]string{
			annotations.HajimariGroupAnnotation: "Security",
		})); len(groups) != 1 || groups[0] != "Security" {
			t.Errorf("groups = %q, want [Security]", groups)
		}
	})

	t.Run("without annotations", func(t *testing.T) {
		apps := listApps(t, config.Config{DefaultEnable: true}, newSampleRoute("vaultwarden", nil))
		if len(apps) != 1 {
			t.Fatalf("apps = %+v, want one app", apps)
		}
		got := apps[0]
		if got.Name != "vaultwarden" || got.Icon != "" || got.Info != "" || got.TargetBlank {
			t.Errorf("app = %+v, want name vaultwarden, no icon, no info, targetBlank false", got)
		}
		if groups := listGroups(t, config.Config{DefaultEnable: true}, newSampleRoute("vaultwarden", nil)); len(groups) != 1 || groups[0] != testNamespace {
			t.Errorf("groups = %q, want [%s]", groups, testNamespace)
		}
	})
}

// listGroups returns the names of the groups of the apps from the given objects.
func listGroups(t *testing.T, appConfig config.Config, objects ...runtime.Object) []string {
	t.Helper()
	logger, _ := logtest.NewNullLogger()
	groups, err := NewList(fake.NewSimpleClientset(), newFakeClient(t, objects...), appConfig, logger).Populate(testNamespace).Get()
	if err != nil {
		t.Fatalf("list apps: %v", err)
	}
	var names []string
	for _, group := range groups {
		names = append(names, group.Group)
	}
	return names
}

// newEndpointSlice returns an EndpointSlice of the service in testNamespace with one endpoint per entry in ready.
func newEndpointSlice(service string, ready ...bool) *discoveryv1.EndpointSlice {
	slice := &discoveryv1.EndpointSlice{
		ObjectMeta: metav1.ObjectMeta{
			Name:      service + "-abc",
			Namespace: testNamespace,
			Labels:    map[string]string{discoveryv1.LabelServiceName: service},
		},
	}
	for _, r := range ready {
		slice.Endpoints = append(slice.Endpoints, discoveryv1.Endpoint{Conditions: discoveryv1.EndpointConditions{Ready: pointer.Of(r)}})
	}
	return slice
}

// Status from the endpoints of the backendRef, as for Ingresses.
func TestStatus_BackendRef(t *testing.T) {
	t.Run("two endpoints, one ready", func(t *testing.T) {
		apps := listApps(t, config.Config{DefaultEnable: true},
			newSampleRoute("vaultwarden", nil),
			newEndpointSlice("vaultwarden", true, false),
		)
		if len(apps) != 1 {
			t.Fatalf("apps = %+v, want one app", apps)
		}
		if got := apps[0].Replicas; got.Total != 2 || got.Available != 1 || got.PctReady != 50 {
			t.Errorf("replicas = %+v, want total 2, available 1, pctReady 50", got)
		}
	})

	t.Run("statusCheckEnabled false", func(t *testing.T) {
		apps := listApps(t, config.Config{DefaultEnable: true},
			newSampleRoute("vaultwarden", map[string]string{annotations.HajimariStatusCheckEnabledAnnotation: "false"}),
			newEndpointSlice("vaultwarden", true, false),
		)
		if len(apps) != 1 {
			t.Fatalf("apps = %+v, want one app", apps)
		}
		if got := apps[0].Replicas; got != (models.ReplicaInfo{}) {
			t.Errorf("replicas = %+v, want no status (zero value)", got)
		}
	})
}

// Only backendRefs to a Service in the namespace of the route count for the status.
// Without such a backendRef there is no status, and the EndpointSlices are not even
// listed, so the replica status logs no error for an empty list of services.
func TestStatus_OnlyServicesInTheRouteNamespaceCount(t *testing.T) {
	tests := []struct {
		name        string
		backendRefs []any
	}{
		{"backendRef into another namespace", []any{map[string]any{"name": "vaultwarden", "namespace": "other"}}},
		{"backendRef to something other than a Service", []any{map[string]any{"name": "vaultwarden", "group": "multicluster.x-k8s.io", "kind": "ServiceImport"}}},
		{"route without backendRefs, only a redirect", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			route := newSampleRoute("vaultwarden", nil)
			rule := map[string]any{}
			if tt.backendRefs != nil {
				rule["backendRefs"] = tt.backendRefs
			}
			_ = unstructured.SetNestedSlice(route.Object, []any{rule}, "spec", "rules")
			// The service vaultwarden has ready endpoints in the namespace of the route.
			kubeClient := fake.NewSimpleClientset(newEndpointSlice("vaultwarden", true, true))
			logger, _ := logtest.NewNullLogger()

			apps := listAppsFromClient(t, kubeClient, newFakeClient(t, route), config.Config{DefaultEnable: true}, logger)
			if len(apps) != 1 {
				t.Fatalf("apps = %+v, want one app", apps)
			}

			if got := apps[0].Replicas; got != (models.ReplicaInfo{}) {
				t.Errorf("replicas = %+v, want no status (zero value)", got)
			}
			for _, action := range kubeClient.Actions() {
				if action.GetResource().Resource == "endpointslices" {
					t.Errorf("EndpointSlices listed (%s), want no lookup without a counting backendRef", action.GetVerb())
				}
			}
		})
	}
}
