package services

import (
	"strings"
	"sync"
	"time"

	"github.com/BlauerFasan/hajimari/internal/config"
	"github.com/BlauerFasan/hajimari/internal/hajimari/appgroups"
	"github.com/BlauerFasan/hajimari/internal/hajimari/crdapps"
	"github.com/BlauerFasan/hajimari/internal/hajimari/httprouteapps"
	"github.com/BlauerFasan/hajimari/internal/hajimari/ingressapps"
	"github.com/BlauerFasan/hajimari/internal/kube/util"
	"github.com/BlauerFasan/hajimari/internal/log"
	"github.com/BlauerFasan/hajimari/internal/models"
	"github.com/sirupsen/logrus"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
)

var (
	logger       = log.New()
	mutex        sync.RWMutex
	kubeAppCache []models.AppGroup
)

type AppService interface {
	GetCachedKubeApps() []models.AppGroup
}

type appService struct {
	logger *logrus.Logger
}

// KubeClientFunc returns the Kubernetes client. It is called on every cache update.
type KubeClientFunc func() (kubernetes.Interface, error)

// DynamicClientFunc returns the dynamic Kubernetes client. It is called on every cache update.
type DynamicClientFunc func() (dynamic.Interface, error)

func NewAppService(logger *logrus.Logger, getKubeClient KubeClientFunc, getDynamicClient DynamicClientFunc) *appService {
	// todo: make time configurable
	ticker := time.NewTicker(60 * time.Second)
	updaterChan := make(chan struct{})
	mutex = sync.RWMutex{}

	kubeAppCache = getKubeApps(logger, getKubeClient, getDynamicClient)
	go startKubeAppCacheUpdater(logger, ticker, updaterChan, getKubeClient, getDynamicClient)

	return &appService{logger: logger}
}

func (as *appService) GetCachedKubeApps() []models.AppGroup {
	mutex.RLock() // the updater replaces the cache concurrently
	defer mutex.RUnlock()
	return kubeAppCache
}

func getKubeApps(logger *logrus.Logger, getKubeClient KubeClientFunc, getDynamicClient DynamicClientFunc) []models.AppGroup {
	appConfig, err := config.GetConfig()
	if err != nil {
		logger.Error("Failed to read configuration for hajimari: ", err)
		return nil
	}

	// Without a client the Kubernetes apps stay empty, the rest of Hajimari keeps working.
	kubeClient, err := getKubeClient()
	if err != nil {
		logger.Errorf("Kubernetes apps are not shown: %v", err)
		return nil
	}
	dynClient, err := getDynamicClient()
	if err != nil {
		logger.Errorf("Kubernetes apps are not shown: %v", err)
		return nil
	}

	namespaces, err := util.PopulateNamespaceList(kubeClient, appConfig.NamespaceSelector)
	if err != nil {
		logger.Error("An error occurred while populating namespaces: ", err)
		return nil
	}

	var namespacesString string
	// All Namespaces are selected
	if len(namespaces) == 1 && namespaces[0] == metav1.NamespaceAll {
		namespacesString = "* (All Namespaces)"
	} else {
		namespacesString = strings.Join(namespaces, ", ")
	}

	logger.Debug("Looking for Hajimari objects in the following namespaces: ", namespacesString)

	// Collect Ingress apps

	ingressAppsList := ingressapps.NewList(kubeClient, *appConfig)

	// An error in one source must not suppress the other sources (ADR 0003, point 6).
	ingressApps, err := ingressAppsList.Populate(namespaces...).Get()
	if err != nil {
		logger.Errorf("Could not read all Ingress apps, the other sources are still shown: %v", err)
	}

	// Collect Custom Resource apps

	crdAppsList := crdapps.NewList(dynClient, *appConfig)

	crdApps, err := crdAppsList.Populate(namespaces...).Get()
	if err != nil {
		logger.Errorf("Could not read all Application apps, the other sources are still shown: %v", err)
	}

	// Collect HTTPRoute apps

	httpRouteApps, err := httprouteapps.NewList(kubeClient, dynClient, *appConfig, logger).Populate(namespaces...).Get()
	if err != nil {
		logger.Errorf("Could not read all HTTPRoute apps, the other sources are still shown: %v", err)
	}

	// Merge together: groups with the same name from different sources become one
	// group, in the order Ingress, HTTPRoute, Application (decision G).
	var kubeApps []models.AppGroup
	for _, source := range [][]models.AppGroup{ingressApps, httpRouteApps, crdApps} {
		for _, group := range source {
			for _, app := range group.Apps {
				kubeApps = appgroups.Add(kubeApps, group.Group, app)
			}
		}
	}

	return kubeApps
}

func startKubeAppCacheUpdater(logger *logrus.Logger, ticker *time.Ticker, updaterChan chan struct{}, getKubeClient KubeClientFunc, getDynamicClient DynamicClientFunc) {
	logger.Info("KubeApp cache daemon started")
	for {
		select {
		case <-ticker.C:
			updateKubeAppCache(logger, getKubeClient, getDynamicClient)
		case <-updaterChan:
			// stop the daemon
			return
		}
	}
}

// updateKubeAppCache reads the apps from the cluster and replaces the cache.
func updateKubeAppCache(logger *logrus.Logger, getKubeClient KubeClientFunc, getDynamicClient DynamicClientFunc) {
	mutex.Lock() // lock the cache before writing to it
	kubeAppCache = getKubeApps(logger, getKubeClient, getDynamicClient)
	mutex.Unlock() // unlock the cache after writing to it
}
