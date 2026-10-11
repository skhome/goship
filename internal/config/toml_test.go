package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/internal/config"
)

func TestParseTOML(t *testing.T) {
	t.Parallel()

	text := `
[[plugins]]
name = "go"
path = "./plugin/go"
id = "goship"
`
	conf, err := config.ParseTOML([]byte(text), ".goship.toml")
	require.NoError(t, err)
	require.NotNil(t, conf)
	require.Len(t, conf.Plugins, 1)
	assert.Equal(t, "go", conf.Plugins[0].Name)
	assert.Equal(t, "./plugin/go", conf.Plugins[0].Path)
	assert.Equal(t, "goship", conf.Plugins[0].Extra["id"])
}
