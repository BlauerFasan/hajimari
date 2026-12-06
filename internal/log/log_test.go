package log_test

import (
	"bytes"
	"regexp"
	"testing"

	"github.com/BlauerFasan/hajimari/internal/log"
)

// plan.md block 13: characterizes the output of the logger, so the update of
// github.com/onrik/logrus (filename hook) shows a change of the _source field.
func TestNew_LogLineNamesTheSourceFileAndLine(t *testing.T) {
	t.Setenv("LOG_LEVEL", "")
	logger := log.New()
	var out bytes.Buffer
	logger.Out = &out

	logger.Info("hello") // the line number below must match this line
	const wantSource = `_source="log/log_test.go:19"`

	line := out.String()
	if !regexp.MustCompile(`level=info msg=hello ` + regexp.QuoteMeta(wantSource)).MatchString(line) {
		t.Errorf("log line = %q, want level, message and %s", line, wantSource)
	}
}
