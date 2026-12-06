package util

import (
	"testing"

	"github.com/BlauerFasan/hajimari/internal/util/pointer"
	discoveryv1 "k8s.io/api/discovery/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

// newEndpointSlice returns an EndpointSlice of the service in namespace with one endpoint per entry in ready.
func newEndpointSlice(namespace, service string, ready ...bool) *discoveryv1.EndpointSlice {
	slice := &discoveryv1.EndpointSlice{
		ObjectMeta: metav1.ObjectMeta{
			Name:      service + "-abc",
			Namespace: namespace,
			Labels:    map[string]string{discoveryv1.LabelServiceName: service},
		},
	}
	for _, r := range ready {
		slice.Endpoints = append(slice.Endpoints, discoveryv1.Endpoint{Conditions: discoveryv1.EndpointConditions{Ready: pointer.Of(r)}})
	}
	return slice
}

func TestGetEndpointStatuses_ServiceWithThreeEndpointsTwoReady(t *testing.T) {
	client := fake.NewSimpleClientset(newEndpointSlice("default", "web", true, true, false))

	status := NewReplicaStatusGetter(client).GetEndpointStatuses("default", "web")

	if got := status.GetReplicas(); got != 3 {
		t.Errorf("replicas = %d, want 3", got)
	}
	if got := status.GetAvailableReplicas(); got != 2 {
		t.Errorf("available replicas = %d, want 2", got)
	}
}

func TestGetEndpointStatuses_ServiceWithoutEndpointSlice(t *testing.T) {
	// Counter-check: an EndpointSlice of another service must not count.
	client := fake.NewSimpleClientset(newEndpointSlice("default", "other", true))

	status := NewReplicaStatusGetter(client).GetEndpointStatuses("default", "web")

	if got := status.GetReplicas(); got != 0 {
		t.Errorf("replicas = %d, want 0", got)
	}
	if got := status.GetAvailableReplicas(); got != 0 {
		t.Errorf("available replicas = %d, want 0", got)
	}
}

// plan.md block 6: the API allows an endpoint without conditions.ready (nil),
// which means "unknown, interpret as ready". Before, this crashed with a nil
// pointer dereference.
func TestGetEndpointStatuses_EndpointWithoutReadyCondition_CountsAsReady(t *testing.T) {
	slice := newEndpointSlice("default", "web", false)
	slice.Endpoints = append(slice.Endpoints, discoveryv1.Endpoint{})
	client := fake.NewSimpleClientset(slice)

	status := NewReplicaStatusGetter(client).GetEndpointStatuses("default", "web")

	if got := status.GetReplicas(); got != 2 {
		t.Errorf("replicas = %d, want 2", got)
	}
	if got := status.GetAvailableReplicas(); got != 1 {
		t.Errorf("available replicas = %d, want 1", got)
	}
}
