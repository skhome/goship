package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/internal/config"
)

func TestLoggerWith(t *testing.T) {
	t.Parallel()

	env := New(WithConfig(&config.Config{}))

	buf := new(bytes.Buffer)
	require.NoError(t, env.Initialize(buf))

	logger := env.LoggerWith("plugin", "go")
	logger.Info("hello world")

	output := buf.String()
	assert.Contains(t, output, "hello world")
	assert.Contains(t, output, "plugin=go")
}
