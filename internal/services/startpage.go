package services

import (
	"encoding/json"
	"fmt"

	"github.com/BlauerFasan/hajimari/internal/config"
	"github.com/BlauerFasan/hajimari/internal/models"
	"github.com/BlauerFasan/hajimari/internal/stores"
	"github.com/sirupsen/logrus"
)

type StartpageService interface {
	NewStartpage(startpage *models.Startpage) (string, error)
	GetStartpage(id string) (*models.Startpage, error)
	UpdateStartpage(id string, startpage *models.Startpage) (*models.Startpage, error)
	RemoveStartpage(id string) (*models.Startpage, error)
	ConvertConfigToStartpage(appConfig *config.Config, startpage *models.Startpage) error
}

type startpageService struct {
	store  stores.StartpageStore
	logger *logrus.Logger
}

func NewStartpageService(store stores.StartpageStore, logger *logrus.Logger) *startpageService {
	return &startpageService{store: store, logger: logger}
}

func (s *startpageService) NewStartpage(startpage *models.Startpage) (string, error) {
	return s.store.NewStartpage(startpage)
}

func (s *startpageService) GetStartpage(id string) (*models.Startpage, error) {
	startpage, err := s.store.GetStartpage(id)
	if err != nil {
		return startpage, err
	}

	if len(startpage.Bookmarks) == 0 {
		startpage.Bookmarks = []models.BookmarkGroup{}
	}

	if len(startpage.Groups) > 0 {
		logger.Warnf("Startpage %s contains deprecated option `groups`, please convert it to `bookmarks`", startpage.ID)
	}

	return startpage, err
}

func (s *startpageService) UpdateStartpage(id string, startpage *models.Startpage) (*models.Startpage, error) {
	return s.store.UpdateStartpage(id, startpage)
}

func (s *startpageService) RemoveStartpage(id string) (*models.Startpage, error) {
	return s.store.RemoveStartpage(id)
}

// ConvertConfigToStartpage fills the empty fields of the start page with the values
// from the configuration. An error names the start page (decision M in plan.md).
func (s *startpageService) ConvertConfigToStartpage(appConfig *config.Config, startpage *models.Startpage) error {
	var configInterface map[string]interface{}
	var startpageInterface map[string]interface{}

	configJson, err := json.Marshal(appConfig)
	if err != nil {
		return fmt.Errorf("merge configuration into start page %q: encode configuration: %w", startpage.ID, err)
	}
	if err := json.Unmarshal(configJson, &configInterface); err != nil {
		return fmt.Errorf("merge configuration into start page %q: decode configuration: %w", startpage.ID, err)
	}

	startpageJson, err := json.Marshal(startpage)
	if err != nil {
		return fmt.Errorf("merge configuration into start page %q: encode start page: %w", startpage.ID, err)
	}
	if err := json.Unmarshal(startpageJson, &startpageInterface); err != nil {
		return fmt.Errorf("merge configuration into start page %q: decode start page: %w", startpage.ID, err)
	}

	for k, v := range startpageInterface {
		switch v := v.(type) {
		case string:
			if v == "" && startpageInterface[k] != configInterface[k] {
				startpageInterface[k] = configInterface[k]
			}
		case int:
			if v == 0 && startpageInterface[k] != configInterface[k] {
				startpageInterface[k] = configInterface[k]
			}
		case nil:
			startpageInterface[k] = configInterface[k]
		}
	}

	mergedJson, err := json.Marshal(startpageInterface)
	if err != nil {
		return fmt.Errorf("merge configuration into start page %q: encode merged start page: %w", startpage.ID, err)
	}
	if err := json.Unmarshal(mergedJson, &startpage); err != nil {
		return fmt.Errorf("merge configuration into start page %q: decode merged start page: %w", startpage.ID, err)
	}
	return nil
}
