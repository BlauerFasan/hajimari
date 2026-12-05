package handlers_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	goruntime "runtime"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/viper"
	"github.com/toboshii/hajimari/internal/handlers"
	"github.com/toboshii/hajimari/internal/log"
	"github.com/toboshii/hajimari/internal/models"
	"github.com/toboshii/hajimari/internal/services"
	networkingv1 "k8s.io/api/networking/v1"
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

var applicationResource = schema.GroupVersionResource{Group: "hajimari.io", Version: "v1alpha1", Resource: "applications"}

// newAppServer serves only the app resource. The app service reads the cluster
// through the given fake clients once when it is created.
func newAppServer(t *testing.T, kubeClient kubernetes.Interface, dynClient dynamic.Interface) *httptest.Server {
	t.Helper()
	useDefaultConfig(t)
	viper.Set("defaultEnable", true)
	viper.Set("namespaceSelector", map[string]any{"matchNames": []string{"default"}})

	service := services.NewAppService(log.New(),
		func() kubernetes.Interface { return kubeClient },
		func() dynamic.Interface { return dynClient },
	)
	server := httptest.NewServer(handlers.NewAppResource(service).AppRoutes())
	t.Cleanup(server.Close)
	return server
}

func newKubeClientWithIngress() *fake.Clientset {
	return fake.NewSimpleClientset(&networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{Name: "ingress-app", Namespace: "default"},
	})
}

func newDynamicClientWithApplication() *dynamicfake.FakeDynamicClient {
	application := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "hajimari.io/v1alpha1",
		"kind":       "Application",
		"metadata":   map[string]any{"name": "crd-app", "namespace": "default"},
		"spec":       map[string]any{"name": "crd-app", "url": "https://crd.example"},
	}}
	return dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{applicationResource: "ApplicationList"},
		application,
	)
}

// listAppNames calls GET /apps and returns the sorted names of all apps.
func listAppNames(t *testing.T, server *httptest.Server) []string {
	t.Helper()
	var groups []models.AppGroup
	resp := do(t, http.MethodGet, server.URL+"/", "", &groups)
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

func TestListApps_IngressListFails_NoKubernetesAppsAtAll(t *testing.T) {
	t.Run("positive control: without an error both sources appear", func(t *testing.T) {
		server := newAppServer(t, newKubeClientWithIngress(), newDynamicClientWithApplication())

		got := listAppNames(t, server)

		if want := []string{"crd-app", "ingress-app"}; len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
			t.Fatalf("apps = %q, want %q", got, want)
		}
	})

	t.Run("listing Ingresses fails", func(t *testing.T) {
		kubeClient := newKubeClientWithIngress()
		// Like the real typed client, the reactor returns an empty list together with the error.
		kubeClient.PrependReactor("list", "ingresses", func(k8stesting.Action) (bool, runtime.Object, error) {
			return true, &networkingv1.IngressList{}, errors.New("ingresses unavailable")
		})
		server := newAppServer(t, kubeClient, newDynamicClientWithApplication())

		got := listAppNames(t, server)

		// Today not even the Application appears. Known bug, plan.md block 5
		// fixes it and adjusts this expectation to ["crd-app"].
		if len(got) != 0 {
			t.Errorf("apps = %q, want none (today's behavior)", got)
		}
	})
}

func TestListApps_ApplicationListFails_Crashes(t *testing.T) {
	dynClient := newDynamicClientWithApplication()
	// Like the real dynamic client, the reactor returns no list together with the error.
	dynClient.PrependReactor("list", "applications", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.New("applications unavailable")
	})

	// Today the app service crashes while it fills its cache, because
	// internal/kube/lists/crdapps reads apps.Items of the nil list after the error.
	// Known bug, plan.md block 5 fixes it and replaces this test.
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("no crash, want a crash (today's behavior)")
		}
		err, ok := r.(goruntime.Error)
		if !ok || !strings.Contains(err.Error(), "nil pointer dereference") {
			t.Errorf("crash = %v, want a nil pointer dereference", r)
		}
	}()
	newAppServer(t, newKubeClientWithIngress(), dynClient)
}
