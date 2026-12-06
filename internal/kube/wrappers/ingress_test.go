package wrappers_test

import (
	"testing"

	"github.com/BlauerFasan/hajimari/internal/annotations"
	"github.com/BlauerFasan/hajimari/internal/kube/wrappers"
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

func TestGetURL_TLSHostAndRulePath_IsHTTPSWithoutTrailingSlash(t *testing.T) {
	ingress := newIngress(nil)
	ingress.Spec = networkingv1.IngressSpec{
		TLS: []networkingv1.IngressTLS{{Hosts: []string{"a.example"}}},
		Rules: []networkingv1.IngressRule{{
			Host: "a.example",
			IngressRuleValue: networkingv1.IngressRuleValue{
				HTTP: &networkingv1.HTTPIngressRuleValue{
					Paths: []networkingv1.HTTPIngressPath{{Path: "/app/"}},
				},
			},
		}},
	}

	got := wrappers.NewIngressWrapper(ingress).GetURL()

	if want := "https://a.example/app"; got != want {
		t.Errorf("GetURL() = %q, want %q", got, want)
	}
}

func TestGetURL_RuleHostWithoutTLSAndPath_IsHTTP(t *testing.T) {
	ingress := newIngress(nil)
	ingress.Spec = networkingv1.IngressSpec{
		Rules: []networkingv1.IngressRule{{Host: "b.example"}},
	}

	got := wrappers.NewIngressWrapper(ingress).GetURL()

	if want := "http://b.example"; got != want {
		t.Errorf("GetURL() = %q, want %q", got, want)
	}
}

func TestGetURL_WithoutRulesAndURLAnnotation_IsEmpty(t *testing.T) {
	ingress := newIngress(nil)

	got := wrappers.NewIngressWrapper(ingress).GetURL()

	if got != "" {
		t.Errorf("GetURL() = %q, want empty", got)
	}
}

func TestGetName_AppNameAnnotationBeforeIngressName(t *testing.T) {
	tests := []struct {
		name        string
		annotations map[string]string
		want        string
	}{
		{"with appName annotation", map[string]string{annotations.HajimariAppNameAnnotation: "My App"}, "My App"},
		{"without appName annotation", nil, "web"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wrappers.NewIngressWrapper(newIngress(tt.annotations)).GetName()

			if got != tt.want {
				t.Errorf("GetName() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetGroup_GroupAnnotationBeforeNamespace(t *testing.T) {
	tests := []struct {
		name        string
		annotations map[string]string
		want        string
	}{
		{"with group annotation", map[string]string{annotations.HajimariGroupAnnotation: "Media"}, "Media"},
		{"without group annotation", nil, "default"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wrappers.NewIngressWrapper(newIngress(tt.annotations)).GetGroup()

			if got != tt.want {
				t.Errorf("GetGroup() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetStatusCheckEnabled_FromAnnotation(t *testing.T) {
	tests := []struct {
		name        string
		annotations map[string]string
		want        bool
	}{
		{"without annotation", nil, true},
		{"annotation false", map[string]string{annotations.HajimariStatusCheckEnabledAnnotation: "false"}, false},
		// Today an unreadable value disables the status check.
		{"unreadable annotation", map[string]string{annotations.HajimariStatusCheckEnabledAnnotation: "maybe"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wrappers.NewIngressWrapper(newIngress(tt.annotations)).GetStatusCheckEnabled()

			if got != tt.want {
				t.Errorf("GetStatusCheckEnabled() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetTargetBlank_WithoutAnnotation_IsFalse(t *testing.T) {
	got := wrappers.NewIngressWrapper(newIngress(nil)).GetTargetBlank()

	if got {
		t.Errorf("GetTargetBlank() = %v, want false", got)
	}
}
