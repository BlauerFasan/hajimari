package util

import (
	"context"
	"fmt"

	// v1 "k8s.io/api/apps/v1"
	"github.com/BlauerFasan/hajimari/internal/log"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/selection"
	"k8s.io/client-go/kubernetes"
)

const (
	appNameLabelKey     = "app.kubernetes.io/name"
	serviceNameLabelKey = "kubernetes.io/service-name"
)

var logger = log.New()

// struct for the ReplicaStatusGetter object
type ReplicaStatusGetter struct {
	err               error
	replicas          int
	availableReplicas int
	kubeClient        kubernetes.Interface
}

// Initializes a ReplicaStatusGetter
func NewReplicaStatusGetter(kubeClient kubernetes.Interface) *ReplicaStatusGetter {
	return &ReplicaStatusGetter{
		kubeClient: kubeClient,
	}
}

// Gets replicaStatuses of the services in namespace using the DiscoveryV1 api.
// Returns a new status for each call, so the result does not depend on earlier calls.
func (rsg *ReplicaStatusGetter) GetEndpointStatuses(namespace string, serviceNames ...string) *ReplicaStatusGetter {
	status := &ReplicaStatusGetter{kubeClient: rsg.kubeClient}
	var labelOptions metav1.ListOptions

	// Set LabelOptions to get labels for the service names
	labelRequirements, err := labels.NewRequirement(serviceNameLabelKey, selection.In, serviceNames)
	if err != nil {
		logger.Error("Error setting labelSelector Requirements", err)
	}
	labelOptions.LabelSelector = labels.NewSelector().Add(*labelRequirements).String()

	epslices, err := rsg.kubeClient.DiscoveryV1().EndpointSlices(namespace).List(context.Background(), labelOptions)

	if err != nil {
		logger.Error("Error Getting EndpointSlices: ", err)
		status.err = err
	}

	if len(epslices.Items) > 1 {
		// This scenario can happen if the metrics endpointslices are included in the ingress
		logger.Debug(namespace, "/", serviceNames, " Multiple EndpointSlices found. Will try using all of them.")
	}

	if len(epslices.Items) == 0 {
		// This is indication that labels are mismatched somewhere
		logger.Debug(namespace, "/", serviceNames, " No EndpointSlice Found")
	}

	replicas := 0
	availableReplicas := 0

	for _, epslice := range epslices.Items {
		logger.Debug("Checking EndpointSlice: ", epslice.Name)
		replicas = replicas + len(epslice.Endpoints)
		for _, ep := range epslice.Endpoints {
			// Without a ready condition the state is unknown, the API says to interpret it as ready
			if ep.Conditions.Ready == nil || *ep.Conditions.Ready {
				availableReplicas = availableReplicas + 1
			}
		}
	}

	if replicas == 0 {
		status.err = fmt.Errorf("no endpoints found for %s/%v", namespace, serviceNames)
	} else {
		status.replicas = replicas
		status.availableReplicas = availableReplicas
	}

	return status
}

// Gets the current value of replicas
func (rsg *ReplicaStatusGetter) GetReplicas() int {
	if rsg.err != nil {
		logger.Warn(rsg.err)
		return 0
	}
	return rsg.replicas
}

// Gets the current value of replicas
func (rsg *ReplicaStatusGetter) GetAvailableReplicas() int {
	if rsg.err != nil {
		logger.Warn(rsg.err)
		return 0
	}
	return rsg.availableReplicas
}

// Gets the current ratio of availableReplicas to replicas, between 0 and 1, not rounded.
// Without replicas rsg.err is set, so there is no division by zero.
func (rsg *ReplicaStatusGetter) GetRatio() float64 {
	if rsg.err != nil {
		logger.Warn(rsg.err)
		return 0
	}
	return float64(rsg.availableReplicas) / float64(rsg.replicas)
}
