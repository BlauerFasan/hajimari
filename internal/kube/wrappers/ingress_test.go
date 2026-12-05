package wrappers_test

import (
	"testing"

	"github.com/toboshii/hajimari/internal/annotations"
	"github.com/toboshii/hajimari/internal/kube/wrappers"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// newIngress returns an Ingress named web in namespace default with the given annotations.
func newIngress(annotations map[string]string) *networkingv1.Ingress {
	return &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:        "web",
			Namespace:   "default",
			Annotations: annotations,
		},
	}
}

func TestGetURL_URLAnnotation_IsUsedAsIs(t *testing.T) {
	ingress := newIngress(map[string]string{
		annotations.HajimariURLAnnotation: "https://x.example/path",
	})

	got := wrappers.NewIngressWrapper(ingress).GetURL()

	if want := "https://x.example/path"; got != want {
		t.Errorf("GetURL() = %q, want %q", got, want)
	}
}

func TestGetURL_InvalidURLAnnotation_IsEmpty(t *testing.T) {
	ingress := newIngress(map[string]string{
		annotations.HajimariURLAnnotation: "not a url",
	})

	got := wrappers.NewIngressWrapper(ingress).GetURL()

	if got != "" {
		t.Errorf("GetURL() = %q, want empty", got)
	}
}
