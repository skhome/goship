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
    path: ./plugin/go
    id: goship
`
	conf, err := config.ParseYAML([]byte(text), ".goship.yaml")
	require.NoError(t, err)
	require.NotNil(t, conf)
	require.Len(t, conf.Plugins, 1)
	assert.Equal(t, "go", conf.Plugins[0].Name)
	assert.Equal(t, "./plugin/go", conf.Plugins[0].Path)
	assert.Equal(t, conf.Plugins[0].Extra["id"], "goship")
}
