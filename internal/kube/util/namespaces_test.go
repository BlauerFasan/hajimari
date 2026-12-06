package util_test

import (
	"reflect"
	"sort"
	"testing"

	"github.com/BlauerFasan/hajimari/internal/config"
	"github.com/BlauerFasan/hajimari/internal/kube/util"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestPopulateNamespaceList_Any_IsExactlyAllNamespaces(t *testing.T) {
	// MatchNames is set as well, to show that Any takes precedence.
	selector := config.NamespaceSelector{Any: true, MatchNames: []string{"a"}}

	got, err := util.PopulateNamespaceList(fake.NewSimpleClientset(), selector)
	if err != nil {
		t.Fatalf("PopulateNamespaceList() error = %v", err)
	}

	if want := []string{metav1.NamespaceAll}; !reflect.DeepEqual(got, want) {
		t.Errorf("PopulateNamespaceList() = %q, want %q", got, want)
	}
}

func TestPopulateNamespaceList_MatchNamesWithDuplicate_IsDeduplicatedInOrder(t *testing.T) {
	selector := config.NamespaceSelector{MatchNames: []string{"a", "b", "a"}}

	got, err := util.PopulateNamespaceList(fake.NewSimpleClientset(), selector)
	if err != nil {
		t.Fatalf("PopulateNamespaceList() error = %v", err)
	}

	if want := []string{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("PopulateNamespaceList() = %q, want %q", got, want)
	}
}

func TestPopulateNamespaceList_LabelSelectorAndMatchNames_AreCombinedWithoutDuplicates(t *testing.T) {
	tests := []struct {
		name       string
		matchNames []string
		want       []string
	}{
		// c has no label: it is only in the result because of matchNames.
		{"matchNames adds a namespace without the label", []string{"c"}, []string{"a", "b", "c"}},
		// a has the label and is in matchNames: it appears only once.
		{"namespace with the label and in matchNames", []string{"a"}, []string{"a", "b"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := fake.NewSimpleClientset(
				newNamespace("a", map[string]string{"team": "x"}),
				newNamespace("b", map[string]string{"team": "x"}),
				newNamespace("c", nil),
				// Counter-check: neither the label team: x nor in matchNames.
				newNamespace("d", nil),
				newNamespace("e", map[string]string{"team": "y"}),
			)
			selector := config.NamespaceSelector{
				MatchNames:    tt.matchNames,
				LabelSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"team": "x"}},
			}

			got, err := util.PopulateNamespaceList(client, selector)
			if err != nil {
				t.Fatalf("PopulateNamespaceList() error = %v", err)
			}

			// The order of the listed namespaces comes from the API, it is not part of this test.
			sort.Strings(got)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("PopulateNamespaceList() = %q, want %q", got, tt.want)
			}
		})
	}
}

func newNamespace(name string, labels map[string]string) *corev1.Namespace {
	return &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: labels}}
}
