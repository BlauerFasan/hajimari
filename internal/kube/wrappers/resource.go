package wrappers

import (
	"github.com/BlauerFasan/hajimari/internal/annotations"
	utilStrings "github.com/BlauerFasan/hajimari/internal/util/strings"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ResourceWrapper reads the app fields that come from the name, the namespace and
// the hajimari.io annotations of any Kubernetes resource (Ingress, HTTPRoute).
type ResourceWrapper struct {
	resource metav1.Object
}

// NewResourceWrapper creates a ResourceWrapper for resource
func NewResourceWrapper(resource metav1.Object) *ResourceWrapper {
	return &ResourceWrapper{resource: resource}
}

// GetAnnotationValue extracts an annotation's value present on the resource
func (rw *ResourceWrapper) GetAnnotationValue(annotationKey string) string {
	if value, ok := rw.resource.GetAnnotations()[annotationKey]; ok {
		return value
	}
	return ""
}

// GetName func extracts name of the resource wrapped by the object
func (rw *ResourceWrapper) GetName() string {
	if nameFromAnnotation := rw.GetAnnotationValue(annotations.HajimariAppNameAnnotation); nameFromAnnotation != "" {
		return nameFromAnnotation
	}
	return rw.resource.GetName()
}

// GetNamespace func extracts namespace of the resource wrapped by the object
func (rw *ResourceWrapper) GetNamespace() string {
	return rw.resource.GetNamespace()
}

// GetGroup func extracts group name from the resource
func (rw *ResourceWrapper) GetGroup() string {
	if groupFromAnnotation := rw.GetAnnotationValue(annotations.HajimariGroupAnnotation); groupFromAnnotation != "" {
		return groupFromAnnotation
	}
	return rw.GetNamespace()
}

// GetInfo func extracts the info text from the resource
func (rw *ResourceWrapper) GetInfo() string {
	if infoFromAnnotation := rw.GetAnnotationValue(annotations.HajimariInfoAnnotation); infoFromAnnotation != "" {
		return infoFromAnnotation
	}
	return ""
}

// GetStatusCheckEnabled func extracts statusCheck feature gate from the resource
// @default true
func (rw *ResourceWrapper) GetStatusCheckEnabled() bool {
	if statusCheckEnabledFromAnnotation := rw.GetAnnotationValue(annotations.HajimariStatusCheckEnabledAnnotation); statusCheckEnabledFromAnnotation != "" {
		return utilStrings.ParseBool(statusCheckEnabledFromAnnotation)
	}
	return true
}

// GetTargetBlank func extracts open in new window feature gate from the resource
// @default false
func (rw *ResourceWrapper) GetTargetBlank() bool {
	if targetBlankFromAnnotation := rw.GetAnnotationValue(annotations.HajimariTargetBlankAnnotation); targetBlankFromAnnotation != "" {
		return utilStrings.ParseBool(targetBlankFromAnnotation)
	}
	return false
}
