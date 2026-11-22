package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/internal/config"
)

func TestInitializeLogging(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		verbose     bool
		checkResult func(t *testing.T, out string)
	}{
		{
			name:    "default",
			verbose: false,
			checkResult: func(t *testing.T, out string) {
				assert.NotContains(t, out, "[DEBUG] message")
				assert.Contains(t, out, "[INFO] message")
				assert.Contains(t, out, "[WARN] message")
				assert.Contains(t, out, "[ERROR] message")
			},
		},
		{
			name:    "verbose",
			verbose: true,
			checkResult: func(t *testing.T, out string) {
				assert.Contains(t, out, "[DEBUG] message")
				assert.Contains(t, out, "[INFO] message")
				assert.Contains(t, out, "[WARN] message")
				assert.Contains(t, out, "[ERROR] message")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			env := New(WithConfig(&config.Config{}))
			env.verbose = tt.verbose

			buf := new(bytes.Buffer)
			env.initializeLogging(buf)

			require.NotNil(t, env.logger, "logger should be set")
			logger := env.Logger()

			logger.Debug("[DEBUG] message")
			logger.Info("[INFO] message")
			logger.Warn("[WARN] message")
			logger.Error("[ERROR] message")

			tt.checkResult(t, buf.String())
		})
	}
}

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
