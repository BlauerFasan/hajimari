package kube

import (
	"fmt"
	"os"

	"github.com/BlauerFasan/hajimari/internal/log"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

var (
	logger = log.New()
)

// getConfig returns the in-cluster configuration, otherwise the one from KUBECONFIG
// or ~/.kube/config. Without a readable configuration it returns an error that says why.
func getConfig() (*rest.Config, error) {
	config, inClusterErr := rest.InClusterConfig()
	if inClusterErr == nil {
		return config, nil
	}
	logger.Error("Could not load in-cluster config")

	configPath := os.Getenv("KUBECONFIG")
	if configPath == "" {
		configPath = os.Getenv("HOME") + "/.kube/config"
	}
	config, err := clientcmd.BuildConfigFromFlags("", configPath)
	if err != nil {
		return nil, fmt.Errorf("no readable Kubernetes configuration: not in a cluster (%v), and kubeconfig %q: %w", inClusterErr, configPath, err)
	}

	return config, nil
}

// GetClient returns a k8s clientset
func GetClient() (kubernetes.Interface, error) {
	config, err := getConfig()
	if err != nil {
		return nil, err
	}

	client, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("create Kubernetes client: %w", err)
	}

	return client, nil
}

// GetDynamicClient returns a dynamic k8s client
func GetDynamicClient() (dynamic.Interface, error) {
	config, err := getConfig()
	if err != nil {
		return nil, err
	}

	client, err := dynamic.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("create dynamic Kubernetes client: %w", err)
	}

	return client, nil
}
