package services

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/BlauerFasan/hajimari/internal/config"
	"github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
	"github.com/spf13/viper"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/fake"
)

// plan.md block 5: reading the cache while it is updated must not race.
// Only meaningful with the race detector (make check runs go test -race, decision L).
func TestAppCache_ReadDuringUpdate_NoRace(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	config.SetDefaults()
	viper.Set("defaultEnable", true)
	viper.Set("namespaceSelector", map[string]any{"matchNames": []string{"default"}})

	kubeClient := fake.NewSimpleClientset(&networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{Name: "ingress-app", Namespace: "default"},
	})
	dynClient := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{
			{Group: "hajimari.io", Version: "v1alpha1", Resource: "applications"}:       "ApplicationList",
			{Group: "gateway.networking.k8s.io", Version: "v1", Resource: "httproutes"}: "HTTPRouteList",
		})
	getKubeClient := func() (kubernetes.Interface, error) { return kubeClient, nil }
	getDynamicClient := func() (dynamic.Interface, error) { return dynClient, nil }
	logger, _ := logtest.NewNullLogger()
	service := NewAppService(logger, getKubeClient, getDynamicClient)

	// The readers keep reading until all updates are done, so reading and updating overlap.
	const readers, updates = 4, 20
	done := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-done:
					return
				default:
				}
				if apps := service.GetCachedKubeApps(); len(apps) != 1 {
					t.Errorf("GetCachedKubeApps() = %+v, want one group", apps)
					return
				}
			}
		}()
	}
	for j := 0; j < updates; j++ {
		updateKubeAppCache(logger, getKubeClient, getDynamicClient)
	}
	close(done)
	wg.Wait()
}

// plan.md block 5: without a Kubernetes client the Kubernetes apps stay empty,
// and the error message explains why.
func TestAppService_WithoutKubernetesClient_EmptyAndLogged(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	config.SetDefaults()
	viper.Set("namespaceSelector", map[string]any{"matchNames": []string{"default"}})
	noConfig := errors.New("no readable Kubernetes configuration")
	logger, hook := logtest.NewNullLogger()

	service := NewAppService(logger,
		func() (kubernetes.Interface, error) { return nil, noConfig },
		func() (dynamic.Interface, error) { return nil, noConfig },
	)

	if apps := service.GetCachedKubeApps(); len(apps) != 0 {
		t.Errorf("GetCachedKubeApps() = %+v, want none", apps)
	}
	logged := false
	for _, entry := range hook.AllEntries() {
		if entry.Level == logrus.ErrorLevel && strings.Contains(entry.Message, noConfig.Error()) {
			logged = true
		}
	}
	if !logged {
		t.Errorf("no error log entry with %q", noConfig)
	}
}
