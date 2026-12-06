// Package httproutes lists Gateway API HTTPRoutes through the dynamic client
// (plan.md, decision E), without a dependency on sigs.k8s.io/gateway-api.
package httproutes

import (
	"context"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
)

// Resource is the HTTPRoute resource of the Gateway API.
var Resource = schema.GroupVersionResource{
	Group:    "gateway.networking.k8s.io",
	Version:  "v1",
	Resource: "httproutes",
}

// GatewayResource is the Gateway resource of the Gateway API, read to find the scheme of a route.
var GatewayResource = schema.GroupVersionResource{
	Group:    "gateway.networking.k8s.io",
	Version:  "v1",
	Resource: "gateways",
}

// List lists HTTPRoutes
type List struct {
	err       error // Used for forwarding errors
	items     []unstructured.Unstructured
	dynClient dynamic.Interface
}

// NewList creates a List that you can use to query HTTPRoutes
func NewList(dynClient dynamic.Interface) *List {
	return &List{dynClient: dynClient}
}

// Populate lists the HTTPRoutes in the given namespaces
func (rl *List) Populate(namespaces ...string) *List {
	for _, namespace := range namespaces {
		routes, err := rl.dynClient.
			Resource(Resource).
			Namespace(namespace).
			List(context.Background(), metav1.ListOptions{})
		if apierrors.IsNotFound(err) {
			// The HTTPRoute CRD is not installed: no HTTPRoutes, not an error (plan.md, decision D)
			continue
		}
		if err != nil {
			rl.err = fmt.Errorf("list HTTPRoutes in namespace %q: %w", namespace, err)
			continue
		}
		rl.items = append(rl.items, routes.Items...)
	}

	return rl
}

// Get returns the HTTPRoutes currently present in List
func (rl *List) Get() ([]unstructured.Unstructured, error) {
	return rl.items, rl.err
}
