package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoggerWith(t *testing.T) {
	t.Parallel()

	env := New()

	buf := new(bytes.Buffer)
	env.InitializeLogging(buf)

	logger := env.LoggerWith("plugin", "go")
	logger.Info("hello world")

	output := buf.String()
	assert.Contains(t, output, "hello world")
	assert.Contains(t, output, "plugin=go")
}
