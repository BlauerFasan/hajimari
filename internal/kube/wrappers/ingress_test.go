package wrappers_test

import (
	"testing"

	"github.com/toboshii/hajimari/internal/annotations"
	"github.com/toboshii/hajimari/internal/kube/wrappers"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestGetURL_URLAnnotation_IsUsedAsIs(t *testing.T) {
	ingress := &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "web",
			Namespace: "default",
			Annotations: map[string]string{
				annotations.HajimariURLAnnotation: "https://x.example/path",
			},
		},
	}

	got := wrappers.NewIngressWrapper(ingress).GetURL()

	if want := "https://x.example/path"; got != want {
		t.Errorf("GetURL() = %q, want %q", got, want)
	}
}
