package crdapps

import (
	"github.com/BlauerFasan/hajimari/internal/annotations"
	"github.com/BlauerFasan/hajimari/internal/config"
	"github.com/BlauerFasan/hajimari/internal/hajimari/appgroups"
	"github.com/BlauerFasan/hajimari/internal/kube/lists/crdapps"
	"github.com/BlauerFasan/hajimari/internal/kube/types/v1alpha1"
	"github.com/BlauerFasan/hajimari/internal/kube/wrappers"
	"github.com/BlauerFasan/hajimari/internal/log"
	"github.com/BlauerFasan/hajimari/internal/models"
	"github.com/mitchellh/mapstructure"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/dynamic"
)

var (
	logger = log.New()
)

// List struct is used for listing hajimari apps
type List struct {
	appConfig config.Config
	err       error // Used for forwarding errors
	items     []models.AppGroup
	dynClient dynamic.Interface
}

// NewList func creates a new instance of apps lister
func NewList(dynClient dynamic.Interface, appConfig config.Config) *List {
	return &List{
		appConfig: appConfig,
		dynClient: dynClient,
	}
}

// Populate function that populates a list of hajimari apps from ingresses in selected namespaces
func (al *List) Populate(namespaces ...string) *List {
	appsList, err := crdapps.NewList(al.dynClient, al.appConfig).
		Populate(namespaces...).
		Get()

	// Apply Instance filter
	// The filter must not overwrite an error from listing the Applications.
	if len(al.appConfig.InstanceName) != 0 {
		var filterErr error
		appsList, filterErr = crdapps.NewList(al.dynClient, al.appConfig, appsList...).
			Get()
		if err == nil {
			err = filterErr
		}
	}

	if err != nil {
		al.err = err
	}

	al.items = appsToHajimariApps(appsList)

	return al
}

// Get function returns the apps currently present in List
func (al *List) Get() ([]models.AppGroup, error) {
	return al.items, al.err
}

func appsToHajimariApps(apps []unstructured.Unstructured) (appGroups []models.AppGroup) {
	for _, app := range apps {
		name := app.GetName()
		namespace := app.GetNamespace()

		logger.Debugf("Found apps with Name '%v' in Namespace '%v'", name, namespace)

		appObj := v1alpha1.Application{}
		err := mapstructure.Decode(app.UnstructuredContent(), &appObj)
		if err != nil {
			logger.Errorf("Could not unmarshall object %s/%s: %v", namespace, name, err)
		}

		wrapper := wrappers.NewAppWrapper(&appObj)

		appGroups = appgroups.Add(appGroups, wrapper.GetGroup(), models.App{
			Name:        wrapper.GetName(),
			Icon:        wrapper.GetAnnotationValue(annotations.HajimariIconAnnotation),
			URL:         wrapper.GetURL(),
			TargetBlank: wrapper.GetTargetBlank(),
			Info:        wrapper.GetInfo(),
		})
	}
	return
}
