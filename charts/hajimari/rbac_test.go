package chart_test

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"
)

type rule struct {
	APIGroups []string `yaml:"apiGroups"`
	Resources []string `yaml:"resources"`
	Verbs     []string `yaml:"verbs"`
}

type manifest struct {
	Kind  string `yaml:"kind"`
	Rules []rule `yaml:"rules"`
}

// clusterRoleRules renders the chart with the CI values and returns the rules of the ClusterRole.
// The test needs helm, so it only runs with CHART_TEST=1 (set by `make chart-check`).
func clusterRoleRules(t *testing.T) []rule {
	t.Helper()
	if os.Getenv("CHART_TEST") != "1" {
		t.Skip("set CHART_TEST=1 to render the chart (needs helm, see make chart-check)")
	}
	var out, stderr bytes.Buffer
	cmd := exec.Command("helm", "template", "hajimari", ".", "-f", "ci/ct-values.yaml")
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("helm template: %v\n%s", err, stderr.String())
	}
	dec := yaml.NewDecoder(&out)
	for {
		var m manifest
		if err := dec.Decode(&m); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("decode rendered manifest: %v", err)
		}
		if m.Kind == "ClusterRole" {
			return m.Rules
		}
	}
	t.Fatal("no ClusterRole in the rendered chart")
	return nil
}

func TestClusterRoleReadsGatewayAPI(t *testing.T) {
	got := clusterRoleRules(t)
	want := []rule{
		{[]string{"", "extensions", "networking.k8s.io", "discovery.k8s.io"}, []string{"ingresses", "namespaces", "endpointslices"}, []string{"get", "list"}},
		{[]string{"hajimari.io"}, []string{"applications"}, []string{"get", "list"}},
		{[]string{"gateway.networking.k8s.io"}, []string{"httproutes", "gateways"}, []string{"get", "list"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ClusterRole rules:\n got %+v\nwant %+v", got, want)
	}
}

func TestClusterRoleOnlyGetAndList(t *testing.T) {
	for _, r := range clusterRoleRules(t) {
		for _, v := range r.Verbs {
			if v != "get" && v != "list" {
				t.Errorf("verb %q on %v/%v, only get and list are allowed", v, r.APIGroups, r.Resources)
			}
		}
	}
}
