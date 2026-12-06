package wrappers

import (
	"strings"

	"github.com/BlauerFasan/hajimari/internal/annotations"
	v1 "k8s.io/api/networking/v1"
)

// IngressWrapper struct wraps a kubernetes ingress object. Name, group and the other
// fields from the annotations come from the embedded ResourceWrapper.
type IngressWrapper struct {
	*ResourceWrapper
	ingress *v1.Ingress
}

// NewIngressWrapper func creates an instance of IngressWrapper
func NewIngressWrapper(ingress *v1.Ingress) *IngressWrapper {
	return &IngressWrapper{
		ResourceWrapper: NewResourceWrapper(ingress),
		ingress:         ingress,
	}
}

// GetURL func extracts url of the ingress wrapped by the object
func (iw *IngressWrapper) GetURL() string {

	if urlFromAnnotation := iw.GetAnnotationValue(annotations.HajimariURLAnnotation); urlFromAnnotation != "" {
		return URLFromAnnotation(urlFromAnnotation)
	}

	if !iw.rulesExist() {
		logger.Warn("No rules exist in ingress: ", iw.ingress.GetName())
		return ""
	}

	var url string

	if host, exists := iw.tryGetTLSHost(); exists { // Get TLS Host if it exists
		url = host
	} else {
		url = iw.getHost() // Fallback for normal Host
	}

	// Append port + ingressSubPath
	url += iw.getIngressSubPath()

	return url
}

func (iw *IngressWrapper) rulesExist() bool {
	return len(iw.ingress.Spec.Rules) > 0
}

func (iw *IngressWrapper) tryGetTLSHost() (string, bool) {
	if iw.supportsTLS() {
		return "https://" + iw.ingress.Spec.TLS[0].Hosts[0], true
	}

	return "", false
}

func (iw *IngressWrapper) supportsTLS() bool {
	return len(iw.ingress.Spec.TLS) > 0
}

func (iw *IngressWrapper) getHost() string {
	return "http://" + iw.ingress.Spec.Rules[0].Host
}

func (iw *IngressWrapper) getIngressSubPath() string {
	rule := iw.ingress.Spec.Rules[0]
	if rule.HTTP != nil {
		if len(rule.HTTP.Paths) > 0 {
			return strings.TrimRight(rule.HTTP.Paths[0].Path, "/")
		}
	}
	return ""
}
