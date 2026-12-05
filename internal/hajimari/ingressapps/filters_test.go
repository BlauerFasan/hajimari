package ingressapps

import (
	"testing"

	"github.com/toboshii/hajimari/internal/annotations"
	"github.com/toboshii/hajimari/internal/config"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

const testNamespace = "default"

// newIngress returns an Ingress named name in testNamespace with the given annotations.
func newIngress(name string, annotations map[string]string) *networkingv1.Ingress {
	return &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:        name,
			Namespace:   testNamespace,
			Annotations: annotations,
		},
	}
}

// appNames lists the Ingresses through the public interface of the package
// and returns the names of all apps found, across all groups.
func appNames(t *testing.T, appConfig config.Config, ingresses ...*networkingv1.Ingress) []string {
	t.Helper()

	client := fake.NewSimpleClientset()
	for _, ingress := range ingresses {
		if err := client.Tracker().Add(ingress); err != nil {
			t.Fatalf("add ingress %q to fake client: %v", ingress.Name, err)
		}
	}

	groups, err := NewList(client, appConfig).Populate(testNamespace).Get()
	if err != nil {
		t.Fatalf("list apps: %v", err)
	}

	var names []string
	for _, group := range groups {
		for _, app := range group.Apps {
			names = append(names, app.Name)
		}
	}
	return names
}

func TestDefaultEnableFalse_IngressWithoutEnableAnnotation_IsNotShown(t *testing.T) {
	appConfig := config.Config{DefaultEnable: false}

	names := appNames(t, appConfig, newIngress("web", nil))

	if len(names) != 0 {
		t.Errorf("apps = %v, want none", names)
	}
}

func TestDefaultEnableFalse_EnableAnnotationTrue_IsShown(t *testing.T) {
	appConfig := config.Config{DefaultEnable: false}

	names := appNames(t, appConfig, newIngress("web", map[string]string{
		annotations.HajimariEnableAnnotation: "true",
	}))

	if len(names) != 1 || names[0] != "web" {
		t.Errorf("apps = %v, want [web]", names)
	}
}

// Today only exactly "true" enables an Ingress, the comparison is case-sensitive.
func TestDefaultEnableFalse_EnableAnnotationCapitalizedTrue_IsNotShown(t *testing.T) {
	appConfig := config.Config{DefaultEnable: false}

	names := appNames(t, appConfig, newIngress("web", map[string]string{
		annotations.HajimariEnableAnnotation: "True",
	}))

	if len(names) != 0 {
		t.Errorf("apps = %v, want none", names)
	}
}

func TestDefaultEnableTrue_IngressWithoutEnableAnnotation_IsShown(t *testing.T) {
	appConfig := config.Config{DefaultEnable: true}

	names := appNames(t, appConfig, newIngress("web", nil))

	if len(names) != 1 || names[0] != "web" {
		t.Errorf("apps = %v, want [web]", names)
	}
}

func TestDefaultEnableTrue_EnableAnnotationFalse_IsNotShown(t *testing.T) {
	appConfig := config.Config{DefaultEnable: true}

	names := appNames(t, appConfig, newIngress("web", map[string]string{
		annotations.HajimariEnableAnnotation: "false",
	}))

	if len(names) != 0 {
		t.Errorf("apps = %v, want none", names)
	}
}
