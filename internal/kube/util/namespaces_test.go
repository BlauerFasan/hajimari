package util_test

import (
	"reflect"
	"testing"

	"github.com/toboshii/hajimari/internal/config"
	"github.com/toboshii/hajimari/internal/kube/util"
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
