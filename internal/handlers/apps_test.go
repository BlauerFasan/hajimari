package handlers_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/BlauerFasan/hajimari/internal/annotations"
	"github.com/BlauerFasan/hajimari/internal/handlers"
	"github.com/BlauerFasan/hajimari/internal/models"
	"github.com/BlauerFasan/hajimari/internal/services"
	"github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
	"github.com/spf13/viper"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

// testInstance is the hajimari.io/instance of the test objects, so they also appear with instanceName set.
const testInstance = "a"

var applicationResource = schema.GroupVersionResource{Group: "hajimari.io", Version: "v1alpha1", Resource: "applications"}

var httpRouteResource = schema.GroupVersionResource{Group: "gateway.networking.k8s.io", Version: "v1", Resource: "httproutes"}

// newAppServer serves only the app resource, with one custom app in the configuration
// and the given instanceName (empty for none).
// The app service reads the cluster through the given fake clients once when it is
// created and logs to logger.
func newAppServer(t *testing.T, logger *logrus.Logger, instanceName string, kubeClient kubernetes.Interface, dynClient dynamic.Interface) *httptest.Server {
	t.Helper()
	useDefaultConfig(t)
	viper.Set("defaultEnable", true)
	viper.Set("instanceName", instanceName)
	viper.Set("namespaceSelector", map[string]any{"matchNames": []string{"default"}})
	viper.Set("customApps", []map[string]any{{
		"group": "custom",
		"apps":  []map[string]any{{"name": "custom-app", "url": "https://custom.example"}},
	}})

	service := services.NewAppService(logger,
		func() (kubernetes.Interface, error) { return kubeClient, nil },
		func() (dynamic.Interface, error) { return dynClient, nil },
	)
	server := httptest.NewServer(handlers.NewAppResource(service).AppRoutes())
	t.Cleanup(server.Close)
	return server
}

func newKubeClientWithIngress() *fake.Clientset {
	return fake.NewSimpleClientset(&networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:        "ingress-app",
			Namespace:   "default",
			Annotations: map[string]string{annotations.HajimariInstanceAnnotation: testInstance},
		},
	})
}

// newDynamicClientWithApplication returns a dynamic client with the Application crd-app,
// the HTTPRoute resource registered and the given additional objects.
func newDynamicClientWithApplication(objects ...runtime.Object) *dynamicfake.FakeDynamicClient {
	application := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "hajimari.io/v1alpha1",
		"kind":       "Application",
		"metadata": map[string]any{
			"name":        "crd-app",
			"namespace":   "default",
			"annotations": map[string]any{annotations.HajimariInstanceAnnotation: testInstance},
		},
		"spec": map[string]any{"name": "crd-app", "url": "https://crd.example"},
	}}
	return dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{
			applicationResource: "ApplicationList",
			httpRouteResource:   "HTTPRouteList",
		},
		append([]runtime.Object{application}, objects...)...,
	)
}

// newHTTPRoute returns an HTTPRoute named name in namespace, with testInstance as hajimari.io/instance.
func newHTTPRoute(name, namespace string) *unstructured.Unstructured {
	return &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "gateway.networking.k8s.io/v1",
		"kind":       "HTTPRoute",
		"metadata": map[string]any{
			"name":        name,
			"namespace":   namespace,
			"annotations": map[string]any{annotations.HajimariInstanceAnnotation: testInstance},
		},
		"spec": map[string]any{"hostnames": []any{name + ".example"}},
	}}
}

// listAppNames calls GET on path and returns the sorted names of all apps.
func listAppNames(t *testing.T, server *httptest.Server, path string) []string {
	t.Helper()
	var groups []models.AppGroup
	resp := do(t, http.MethodGet, server.URL+path, "", &groups)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /apps status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	names := []string{}
	for _, group := range groups {
		for _, app := range group.Apps {
			names = append(names, app.Name)
		}
	}
	sort.Strings(names)
	return names
}

// plan.md block 5, first line: an error in one source must not suppress the others
// (ADR 0003, point 6). Replaces the two characterization tests from block 4
// (no Kubernetes apps at all when the Ingresses fail, crash when the Applications fail).
// plan.md block 7 adds the HTTPRoutes as third source.
func TestListApps_OneSourceFails_OtherSourcesStillAppear(t *testing.T) {
	tests := []struct {
		name string
		// failingResource is the resource whose List fails at the fake client, empty for none.
		failingResource string
		wantApps        []string
		// wantLog are the parts the error log entry must contain: source, namespace and cause.
		wantLog []string
	}{
		{
			name:     "positive control: no source fails",
			wantApps: []string{"crd-app", "custom-app", "ingress-app", "route-app"},
		},
		{
			name:            "listing Ingresses fails",
			failingResource: "ingresses",
			wantApps:        []string{"crd-app", "custom-app", "route-app"},
			wantLog:         []string{"Ingress", `"default"`, "ingresses unavailable"},
		},
		{
			name:            "listing Applications fails",
			failingResource: "applications",
			wantApps:        []string{"custom-app", "ingress-app", "route-app"},
			wantLog:         []string{"Application", `"default"`, "applications unavailable"},
		},
		// plan.md block 7: the HTTPRoutes as third source.
		{
			name:            "listing HTTPRoutes fails",
			failingResource: "httproutes",
			wantApps:        []string{"crd-app", "custom-app", "ingress-app"},
			wantLog:         []string{"HTTPRoute", `"default"`, "httproutes unavailable"},
		},
	}

	// plan.md block 5, second line: with instanceName set, the instance filter
	// must not overwrite the error from List.
	for _, instanceName := range []string{"", testInstance} {
		for _, tt := range tests {
			t.Run(fmt.Sprintf("%s, instanceName %q", tt.name, instanceName), func(t *testing.T) {
				kubeClient := newKubeClientWithIngress()
				dynClient := newDynamicClientWithApplication(newHTTPRoute("route-app", "default"))
				switch tt.failingResource {
				case "ingresses":
					// Like the real typed client, the reactor returns an empty list together with the error.
					kubeClient.PrependReactor("list", "ingresses", func(k8stesting.Action) (bool, runtime.Object, error) {
						return true, &networkingv1.IngressList{}, errors.New("ingresses unavailable")
					})
				case "applications":
					// Like the real dynamic client, the reactor returns no list together with the error.
					dynClient.PrependReactor("list", "applications", func(k8stesting.Action) (bool, runtime.Object, error) {
						return true, nil, errors.New("applications unavailable")
					})
				case "httproutes":
					dynClient.PrependReactor("list", "httproutes", func(k8stesting.Action) (bool, runtime.Object, error) {
						return true, nil, errors.New("httproutes unavailable")
					})
				}
				logger, hook := logtest.NewNullLogger()

				got := listAppNames(t, newAppServer(t, logger, instanceName, kubeClient, dynClient), "/")

				if !reflect.DeepEqual(got, tt.wantApps) {
					t.Errorf("apps = %q, want %q", got, tt.wantApps)
				}
				errorLogs := errorMessages(hook)
				if tt.wantLog == nil {
					if len(errorLogs) != 0 {
						t.Errorf("error log = %q, want none", errorLogs)
					}
					return
				}
				if !containsEntryWithAll(errorLogs, tt.wantLog) {
					t.Errorf("error log = %q, want an entry with %q", errorLogs, tt.wantLog)
				}
			})
		}
	}
}

// errorMessages returns the messages of all entries at level error.
func errorMessages(hook *logtest.Hook) []string {
	var messages []string
	for _, entry := range hook.AllEntries() {
		if entry.Level == logrus.ErrorLevel {
			messages = append(messages, entry.Message)
		}
	}
	return messages
}

// containsEntryWithAll reports whether one of the messages contains all parts.
func containsEntryWithAll(messages, parts []string) bool {
	for _, message := range messages {
		all := true
		for _, part := range parts {
			if !strings.Contains(message, part) {
				all = false
				break
			}
		}
		if all {
			return true
		}
	}
	return false
}

// plan.md block 7: HTTPRoutes are read only in the namespaces of namespaceSelector,
// as Ingresses (newAppServer selects "default").
func TestListApps_HTTPRouteOutsideNamespaceSelector_IsNotShown(t *testing.T) {
	logger, _ := logtest.NewNullLogger()
	dynClient := newDynamicClientWithApplication(
		newHTTPRoute("route-default", "default"),
		newHTTPRoute("route-other", "other"),
	)

	got := listAppNames(t, newAppServer(t, logger, "", newKubeClientWithIngress(), dynClient), "/")

	want := []string{"crd-app", "custom-app", "ingress-app", "route-default"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("apps = %q, want %q", got, want)
	}
}

// plan.md block 7, decision D: without the HTTPRoute CRD the API server answers
// 404 Not Found. That is not an error: the other sources appear unchanged and
// nothing is logged at level error.
func TestListApps_HTTPRouteCRDMissing_NoErrorAndOtherSourcesAppear(t *testing.T) {
	dynClient := newDynamicClientWithApplication()
	dynClient.PrependReactor("list", "httproutes", func(k8stesting.Action) (bool, runtime.Object, error) {
		// What the real API server returns for a resource type it does not know.
		return true, nil, apierrors.NewNotFound(schema.GroupResource{Group: "gateway.networking.k8s.io", Resource: "httproutes"}, "")
	})
	logger, hook := logtest.NewNullLogger()

	got := listAppNames(t, newAppServer(t, logger, "", newKubeClientWithIngress(), dynClient), "/")

	want := []string{"crd-app", "custom-app", "ingress-app"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("apps = %q, want %q", got, want)
	}
	if errorLogs := errorMessages(hook); len(errorLogs) != 0 {
		t.Errorf("error log = %q, want none", errorLogs)
	}
}

// plan.md block 7, counter-check to decision D: any other error than a missing
// CRD, for example missing RBAC, is logged with the source and the namespace,
// and the other sources still appear.
func TestListApps_HTTPRoutesForbidden_LoggedAndOtherSourcesAppear(t *testing.T) {
	dynClient := newDynamicClientWithApplication()
	dynClient.PrependReactor("list", "httproutes", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Group: "gateway.networking.k8s.io", Resource: "httproutes"}, "", errors.New("no RBAC"))
	})
	logger, hook := logtest.NewNullLogger()

	got := listAppNames(t, newAppServer(t, logger, "", newKubeClientWithIngress(), dynClient), "/")

	want := []string{"crd-app", "custom-app", "ingress-app"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("apps = %q, want %q", got, want)
	}
	wantLog := []string{"HTTPRoute", `"default"`, "forbidden"}
	if errorLogs := errorMessages(hook); !containsEntryWithAll(errorLogs, wantLog) {
		t.Errorf("error log = %q, want an entry with %q", errorLogs, wantLog)
	}
}

// plan.md block 7: an Ingress and an HTTPRoute in different groups both appear,
// each in its group.
func TestListApps_IngressAndHTTPRouteInDifferentGroups(t *testing.T) {
	route := newHTTPRoute("route-app", "default")
	annotationsOfRoute := route.GetAnnotations()
	annotationsOfRoute[annotations.HajimariGroupAnnotation] = "routes"
	route.SetAnnotations(annotationsOfRoute)
	logger, _ := logtest.NewNullLogger()
	server := newAppServer(t, logger, "", newKubeClientWithIngress(), newDynamicClientWithApplication(route))

	var groups []models.AppGroup
	if resp := do(t, http.MethodGet, server.URL+"/", "", &groups); resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /apps status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	appsByGroup := map[string][]string{}
	for _, group := range groups {
		for _, app := range group.Apps {
			appsByGroup[group.Group] = append(appsByGroup[group.Group], app.Name)
		}
	}
	for group, want := range map[string][]string{"default": {"ingress-app"}, "routes": {"route-app"}} {
		if got := appsByGroup[group]; !reflect.DeepEqual(got, want) {
			t.Errorf("group %q = %q, want %q (all groups: %v)", group, got, want, appsByGroup)
		}
	}
}

// plan.md block 7, decision G: groups with the same name from different sources
// are merged into one group, order Ingress, HTTPRoute, Application.
func TestListApps_SameGroupFromThreeSources_OneGroup(t *testing.T) {
	kubeClient := fake.NewSimpleClientset(&networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:        "ingress-app",
			Namespace:   "default",
			Annotations: map[string]string{annotations.HajimariGroupAnnotation: "home"},
		},
	})
	route := newHTTPRoute("route-app", "default")
	route.SetAnnotations(map[string]string{annotations.HajimariGroupAnnotation: "home"})
	application := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "hajimari.io/v1alpha1",
		"kind":       "Application",
		"metadata":   map[string]any{"name": "crd-home", "namespace": "default"},
		"spec":       map[string]any{"name": "crd-home", "group": "home", "url": "https://crd.example"},
	}}
	logger, _ := logtest.NewNullLogger()
	server := newAppServer(t, logger, "", kubeClient, newDynamicClientWithApplication(route, application))

	var groups []models.AppGroup
	if resp := do(t, http.MethodGet, server.URL+"/", "", &groups); resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /apps status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var homeGroups [][]string
	for _, group := range groups {
		if group.Group != "home" {
			continue
		}
		var names []string
		for _, app := range group.Apps {
			names = append(names, app.Name)
		}
		homeGroups = append(homeGroups, names)
	}
	want := [][]string{{"ingress-app", "route-app", "crd-home"}}
	if !reflect.DeepEqual(homeGroups, want) {
		t.Errorf("groups home = %q, want %q", homeGroups, want)
	}
}

// plan.md block 7, counter-check to decision G: group names are compared
// case-sensitively, home and Home stay two groups (as today).
func TestListApps_GroupsDifferingInCase_StaySeparate(t *testing.T) {
	kubeClient := fake.NewSimpleClientset(&networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:        "ingress-app",
			Namespace:   "default",
			Annotations: map[string]string{annotations.HajimariGroupAnnotation: "home"},
		},
	})
	route := newHTTPRoute("route-app", "default")
	route.SetAnnotations(map[string]string{annotations.HajimariGroupAnnotation: "Home"})
	logger, _ := logtest.NewNullLogger()
	server := newAppServer(t, logger, "", kubeClient, newDynamicClientWithApplication(route))

	var groups []models.AppGroup
	if resp := do(t, http.MethodGet, server.URL+"/", "", &groups); resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /apps status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	got := map[string][]string{}
	for _, group := range groups {
		for _, app := range group.Apps {
			got[group.Group] = append(got[group.Group], app.Name)
		}
	}
	for group, want := range map[string][]string{"home": {"ingress-app"}, "Home": {"route-app"}} {
		if !reflect.DeepEqual(got[group], want) {
			t.Errorf("group %q = %q, want %q (all groups: %v)", group, got[group], want, got)
		}
	}
}
