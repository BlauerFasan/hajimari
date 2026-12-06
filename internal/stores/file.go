package stores

import (
	"fmt"
	"os"

	"github.com/BlauerFasan/hajimari/internal/models"
	gonanoid "github.com/matoous/go-nanoid/v2"
	"gopkg.in/yaml.v3"
)

type fileStore struct {
	StartpageStore
	dataDir string
}

// NewFileStore returns a store that keeps every start page as <dataDir>/<id>.yaml.
func NewFileStore(dataDir string) StartpageStore {
	return &fileStore{dataDir: dataDir}
}

// filePath returns the path of the start page with the given ID.
func (s *fileStore) filePath(id string) string {
	return fmt.Sprintf("%s/%s.yaml", s.dataDir, id)
}

func (s *fileStore) NewStartpage(startpage *models.Startpage) (string, error) {
	id, err := gonanoid.New()
	if err != nil {
		return "", err
	}

	startpage.ID = id

	if data, err := yaml.Marshal(&startpage); err != nil {
		return "", err
	} else if err := os.WriteFile(s.filePath(id), data, 0600); err != nil {
		return "", err
	}

	return startpage.ID, nil
}

func (s *fileStore) GetStartpage(id string) (*models.Startpage, error) {
	file, err := os.ReadFile(s.filePath(id))
	if err != nil {
		return nil, fmt.Errorf("startpage %s doesn't exist", id)
	}
	startpage := models.Startpage{}

	err2 := yaml.Unmarshal(file, &startpage)
	if err2 != nil {
		return nil, err2
	}

	return &startpage, nil
}

func (s *fileStore) UpdateStartpage(id string, startpage *models.Startpage) (*models.Startpage, error) {
	_, err := os.ReadFile(s.filePath(id))
	if err != nil {
		return nil, fmt.Errorf("startpage %s doesn't exist", id)
	}

	if data, err := yaml.Marshal(&startpage); err != nil {
		return nil, err
	} else if err := os.WriteFile(s.filePath(id), data, 0600); err != nil {
		return nil, err
	}

	return startpage, nil
}

func (s *fileStore) RemoveStartpage(id string) (*models.Startpage, error) {
	if _, err := os.Stat(s.filePath(id)); err != nil {
		return nil, fmt.Errorf("startpage %s doesn't exist", id)
	}

	if err := os.Remove(s.filePath(id)); err != nil {
		return nil, err
	}

	return nil, nil
}
