package cli

import (
	"testing"

	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name        string
		env         map[string]string
		checkResult func(t *testing.T, got *EnvSettings)
	}{
		{
			name: "reads config file from env",
			env:  map[string]string{"GOSHIP_CONFIG_FILE": "/etc/goship.toml"},
			checkResult: func(t *testing.T, got *EnvSettings) {
				assert.Equal(t, "/etc/goship.toml", got.configFile)
			},
		},
		{
			name: "empty by default",
			env:  nil,
			checkResult: func(t *testing.T, got *EnvSettings) {
				assert.Empty(t, got.configFile)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for key, value := range test.env {
				t.Setenv(key, value)
			}

			test.checkResult(t, New())
		})
	}
}

func TestAddFlags(t *testing.T) {
	tests := []struct {
		name        string
		configFile  string
		args        []string
		checkResult func(t *testing.T, got *EnvSettings)
		checkError  func(t *testing.T, err error)
	}{
		{
			name:       "flag overrides env",
			configFile: "/from/env.toml",
			args:       []string{"--config", "/from/flag.yaml"},
			checkResult: func(t *testing.T, got *EnvSettings) {
				assert.Equal(t, "/from/flag.yaml", got.configFile)
			},
		},
		{
			name:       "short flag overrides env",
			configFile: "/from/env.toml",
			args:       []string{"-f", "/short.yaml"},
			checkResult: func(t *testing.T, got *EnvSettings) {
				assert.Equal(t, "/short.yaml", got.configFile)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			env := New()
			env.configFile = tt.configFile

			fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
			env.AddFlags(fs)
			err := fs.Parse(tt.args)
			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}
			tt.checkResult(t, env)
		})
	}
}

func TestAddFlags_RegistersConfigFlag(t *testing.T) {
	t.Parallel()

	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	New().AddFlags(fs)

	flag := fs.Lookup("config")
	require.NotNil(t, flag)
	assert.Equal(t, "f", flag.Shorthand)
}

func TestAddFlags_RegistersLogLevelFlag(t *testing.T) {
	t.Parallel()

	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	New().AddFlags(fs)

	flag := fs.Lookup("log-level")
	require.NotNil(t, flag)
	assert.Empty(t, flag.Shorthand)
	assert.Equal(t, "info", flag.DefValue)
}
