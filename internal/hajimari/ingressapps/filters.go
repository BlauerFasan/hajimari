package ingressapps

import (
	"github.com/BlauerFasan/hajimari/internal/config"
	"github.com/BlauerFasan/hajimari/internal/hajimari/filters"
	v1 "k8s.io/api/networking/v1"
)

// For filtering ingresses having hajimari enable annotation set to true
func byHajimariEnableAnnotation(ingress v1.Ingress, appConfig config.Config) bool {
	return filters.ByEnableAnnotation(ingress.Annotations, appConfig)
}

// For filtering ingresses by hajimari instance
func byHajimariInstanceAnnotation(ingress v1.Ingress, appConfig config.Config) bool {
	return filters.ByInstanceAnnotation(ingress.Annotations, appConfig)
}
