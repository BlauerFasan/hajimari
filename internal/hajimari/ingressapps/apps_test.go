package ingressapps

import (
	"testing"

	"github.com/BlauerFasan/hajimari/internal/annotations"
	"github.com/BlauerFasan/hajimari/internal/config"
	"github.com/BlauerFasan/hajimari/internal/models"
	"github.com/BlauerFasan/hajimari/internal/util/pointer"
	discoveryv1 "k8s.io/api/discovery/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
)

// newIngressForService returns an Ingress named web that routes host web.example to the service.
func newIngressForService(service string, annotations map[string]string) *networkingv1.Ingress {
	ingress := newIngress("web", annotations)
	ingress.Spec.Rules = []networkingv1.IngressRule{{
		Host: "web.example",
		IngressRuleValue: networkingv1.IngressRuleValue{HTTP: &networkingv1.HTTPIngressRuleValue{
			Paths: []networkingv1.HTTPIngressPath{{
				Path:    "/",
				Backend: networkingv1.IngressBackend{Service: &networkingv1.IngressServiceBackend{Name: service}},
			}},
		}},
	}}
	return ingress
}

// newEndpointSlice returns an EndpointSlice of the service with one endpoint per entry in ready.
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

// listApps lists the apps from the given objects through the public interface of the package.
func listApps(t *testing.T, appConfig config.Config, objects ...runtime.Object) []models.App {
	t.Helper()
	groups, err := NewList(fake.NewSimpleClientset(objects...), appConfig).Populate(testNamespace).Get()
	if err != nil {
		t.Fatalf("list apps: %v", err)
	}
	var apps []models.App
	for _, group := range groups {
		apps = append(apps, group.Apps...)
	}
	return apps
}

func TestReplicaStatus_ThreeEndpointsTwoReady(t *testing.T) {
	apps := listApps(t, config.Config{DefaultEnable: true},
		newIngressForService("web", nil),
		newEndpointSlice("web", true, true, false),
	)
	if len(apps) != 1 {
		t.Fatalf("apps = %+v, want one app", apps)
	}

	got := apps[0].Replicas
	if got.Total != 3 || got.Available != 2 {
		t.Errorf("replicas total/available = %d/%d, want 3/2", got.Total, got.Available)
	}
	// plan.md block 5: 2 of 3 is 67 %. Up to block 4 it was 100, because the
	// ratio was rounded before * 100.
	if got.PctReady != 67 {
		t.Errorf("replicas pctReady = %v, want 67", got.PctReady)
	}
}

func TestReplicaStatus_NoEndpoints_ZeroWithoutDivisionByZero(t *testing.T) {
	apps := listApps(t, config.Config{DefaultEnable: true},
		newIngressForService("web", nil),
		newEndpointSlice("web"),
	)
	if len(apps) != 1 {
		t.Fatalf("apps = %+v, want one app", apps)
	}

	if got := apps[0].Replicas; got.Total != 0 || got.Available != 0 || got.PctReady != 0 {
		t.Errorf("replicas = %+v, want total, available and pctReady 0", got)
	}
}

func TestReplicaStatus_StatusCheckDisabled_AppWithoutStatus(t *testing.T) {
	apps := listApps(t, config.Config{DefaultEnable: true},
		newIngressForService("web", map[string]string{
			annotations.HajimariStatusCheckEnabledAnnotation: "false",
		}),
		// Endpoints exist, so a status would be available.
		newEndpointSlice("web", true, true, false),
	)
	if len(apps) != 1 {
		t.Fatalf("apps = %+v, want one app", apps)
	}

	if got := apps[0].Replicas; got != (models.ReplicaInfo{}) {
		t.Errorf("replicas = %+v, want no status (zero value)", got)
	}
}

// plan.md block 6: the status of an app must not depend on the app before it.
// Up to block 6 the error "no endpoints" of the first Ingress stayed in the
// shared replica status and the second app showed 0/0.
func TestReplicaStatus_FirstIngressWithoutEndpoints_DoesNotAffectSecond(t *testing.T) {
	first := newIngressForService("aaa", nil)
	first.Name = "aaa"
	second := newIngressForService("bbb", nil)
	second.Name = "bbb"

	apps := listApps(t, config.Config{DefaultEnable: true},
		first,
		second,
		newEndpointSlice("bbb", true, true),
	)
	if len(apps) != 2 || apps[1].Name != "bbb" {
		t.Fatalf("apps = %+v, want aaa and bbb", apps)
	}

	if got := apps[1].Replicas; got.Total != 2 || got.Available != 2 {
		t.Errorf("replicas of bbb total/available = %d/%d, want 2/2", got.Total, got.Available)
	}
}
