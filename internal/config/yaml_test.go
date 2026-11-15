package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/internal/config"
)

func TestParseYAML(t *testing.T) {
	t.Parallel()

	text := `
plugins:
  - name: go
    external:
      command: ./plugin/plugin
      env:
        FOO: bar
      args:
        - "--key"
        - "value"
    id: goship
`
	conf, err := config.ParseYAML([]byte(text), ".goship.yaml")
	require.NoError(t, err)
	require.NotNil(t, conf)
	require.Len(t, conf.Plugins, 1, "should contain 1 plugin")
	assert.Equal(t, "go", conf.Plugins[0].Name)
	assert.Equal(t, "goship", conf.Plugins[0].Extra["id"])
	require.NotNil(t, conf.Plugins[0].External, "should have external configuration")
	assert.Equal(t, "./plugin/plugin", conf.Plugins[0].External.Command)
	assert.Equal(t, "bar", conf.Plugins[0].External.Env["FOO"])
	assert.Equal(t, []string{"--key", "value"}, conf.Plugins[0].External.Args)
}
