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
id = "goship"
[plugins.external]
command = "./plugin/plugin"
args = [ "--key", "value" ]
[plugins.external.env]
FOO = "bar"
`
	conf, err := config.ParseTOML([]byte(text), ".goship.toml")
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
