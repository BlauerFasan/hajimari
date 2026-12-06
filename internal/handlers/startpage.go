package handlers

import (
	"context"
	"errors"
	"net/http"
	"regexp"

	"github.com/BlauerFasan/hajimari/internal/config"
	"github.com/BlauerFasan/hajimari/internal/models"
	"github.com/BlauerFasan/hajimari/internal/services"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

type contextKey int

const contextKeyStartpage contextKey = iota

type startpageResource struct {
	service services.StartpageService
}

func NewStartpageResource(service services.StartpageService) *startpageResource {
	return &startpageResource{service: service}
}

func (rs *startpageResource) StartpageRoutes() chi.Router {
	router := chi.NewRouter()
	router.Get("/", rs.GetDefaultStartpage)
	router.Post("/", rs.CreateStartpage)

	router.Route("/{startpageID}", func(r chi.Router) {
		r.Use(rs.StartpageCtx)
		r.Get("/", rs.GetStartpage)
		r.Put("/", rs.UpdateStartpage)
		r.Delete("/", rs.DeleteStartpage)
	})

	return router
}

// startpageIDPattern matches the IDs the stores create: nanoid with the default
// alphabet A-Za-z0-9_- and the default length 21.
var startpageIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{21}$`)

// isValidStartpageID reports whether id can be the ID of a start page.
func isValidStartpageID(id string) bool {
	return startpageIDPattern.MatchString(id)
}

// StartpageCtx middleware is used to load a Startpage object from
// the URL parameters passed through as the request. In case
// the Startpage could not be found, we stop here and return a 404.
func (sr *startpageResource) StartpageCtx(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var startpage *models.Startpage
		var err error

		if startpageID := chi.URLParam(r, "startpageID"); startpageID != "" {
			// The ID becomes part of a file path in the store: never pass it on unchecked.
			if !isValidStartpageID(startpageID) {
				renderResponse(w, r, ErrNotFound)
				return
			}
			startpage, err = sr.service.GetStartpage(startpageID)
		} else {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		if err != nil {
			renderResponse(w, r, ErrNotFound)
			return
		}

		ctx := context.WithValue(r.Context(), contextKeyStartpage, startpage)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// renderServerError logs err and answers 500 with it.
func (sr *startpageResource) renderServerError(w http.ResponseWriter, r *http.Request, err error) {
	logger.Errorf("Failed to serve start page: %v", err)
	renderResponse(w, r, ErrServerError(err))
}

func (sr *startpageResource) GetStartpage(w http.ResponseWriter, r *http.Request) {
	startpage := r.Context().Value(contextKeyStartpage).(*models.Startpage)

	appConfig, err := config.GetConfig()
	if err != nil {
		logger.Error("Failed to read configuration for hajimari: ", err)
		renderResponse(w, r, ErrServerError(err))
		return
	}

	if err := sr.service.ConvertConfigToStartpage(appConfig, startpage); err != nil {
		sr.renderServerError(w, r, err)
		return
	}

	if err := render.Render(w, r, NewStartpageResponse(startpage)); err != nil {
		renderResponse(w, r, ErrServerError(err))
		return
	}
}

func (sr *startpageResource) GetDefaultStartpage(w http.ResponseWriter, r *http.Request) {
	startpage := models.Startpage{}

	appConfig, err := config.GetConfig()
	if err != nil {
		logger.Error("Failed to read configuration for hajimari: ", err)
		renderResponse(w, r, ErrServerError(err))
		return
	}

	if err := sr.service.ConvertConfigToStartpage(appConfig, &startpage); err != nil {
		sr.renderServerError(w, r, err)
		return
	}

	startpage.Bookmarks = appConfig.GlobalBookmarks

	if err := render.Render(w, r, NewStartpageResponse(&startpage)); err != nil {
		renderResponse(w, r, ErrServerError(err))
		return
	}
}

func (sr *startpageResource) CreateStartpage(w http.ResponseWriter, r *http.Request) {
	data := &StartpageRequest{}
	if err := render.Bind(r, data); err != nil {
		renderResponse(w, r, ErrInvalidRequest(err))
		return
	}

	startpage := data.Startpage

	if _, err := sr.service.NewStartpage(startpage); err != nil {
		logger.Error("Error writing startpage data: ", err)
		renderResponse(w, r, ErrServerError(err))
		return
	}

	render.Status(r, http.StatusCreated)
	renderResponse(w, r, NewStartpageResponse(startpage))
}

func (sr *startpageResource) UpdateStartpage(w http.ResponseWriter, r *http.Request) {
	startpage := r.Context().Value(contextKeyStartpage).(*models.Startpage)

	data := &StartpageRequest{Startpage: startpage}
	if err := render.Bind(r, data); err != nil {
		renderResponse(w, r, ErrInvalidRequest(err))
		return
	}

	startpage = data.Startpage

	if _, err := sr.service.UpdateStartpage(startpage.ID, startpage); err != nil {
		logger.Error("Error writing startpage data: ", err)
		renderResponse(w, r, ErrServerError(err))
		return
	}

	renderResponse(w, r, NewStartpageResponse(startpage))
}

func (sr *startpageResource) DeleteStartpage(w http.ResponseWriter, r *http.Request) {
	var err error

	startpage := r.Context().Value(contextKeyStartpage).(*models.Startpage)

	startpage, err = sr.service.RemoveStartpage(startpage.ID)
	if err != nil {
		renderResponse(w, r, ErrInvalidRequest(err))
		return
	}

	renderResponse(w, r, NewStartpageResponse(startpage))
}

type StartpageRequest struct {
	*models.Startpage

	ProtectedID string `json:"id"`
}

func (s *StartpageRequest) Bind(r *http.Request) error {
	if s.Startpage == nil {
		return errors.New("missing required Startpage fields")
	}

	return nil
}

type StartpageResponse struct {
	*models.Startpage
}

func NewStartpageResponse(startpage *models.Startpage) *StartpageResponse {
	resp := &StartpageResponse{Startpage: startpage}

	return resp
}

func (rd *StartpageResponse) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}
