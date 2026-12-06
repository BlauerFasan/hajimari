package wrappers

import (
	"net/url"

	"github.com/BlauerFasan/hajimari/internal/log"
)

var (
	logger = log.New()
)

// URLFromAnnotation returns the value of hajimari.io/url as URL, or an empty
// string with a warning if it is not a valid URL. Shared by all sources of apps.
func URLFromAnnotation(value string) string {
	parsedURL, err := url.ParseRequestURI(value)
	if err != nil {
		logger.Warn(err)
		return ""
	}
	return parsedURL.String()
}
