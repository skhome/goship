package golang_test

import (
	"testing"

	"github.com/sourcegraph/jsonrpc2"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/internal/plugin/builtin/golang"
)

func TestInitialize(t *testing.T) {
	t.Parallel()

	defaultWorkspace := "/path/to/workspace"

	tests := []struct {
		name        string
		setup       func(t *testing.T, fs afero.Fs)
		params      *protocol.InitializeParams
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, res *protocol.InitializeResult)
	}{
		{
			name: "success",
			setup: func(t *testing.T, fs afero.Fs) {
				require.NoError(t, fs.MkdirAll(defaultWorkspace, 0o755))
			},
			params: &protocol.InitializeParams{WorkspacePath: defaultWorkspace},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err, "Initialize should not return an error")
			},
			checkResult: func(t *testing.T, res *protocol.InitializeResult) {
				require.NotNil(t, res, "result must be returned")
				require.NotNil(t, res.PluginInfo, "plugin info must be set")
				assert.Equal(t, golang.Name, res.PluginInfo.Name)
				assert.True(t, res.Capabilities.BuildProvider, "build provider capability must be declared")
			},
		},
		{
			name:   "missing workspace path",
			params: &protocol.InitializeParams{},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err, "Initialize must reject a missing workspace path")
				var respErr protocol.ResponseError
				require.ErrorAs(t, err, &respErr, "error must be a protocol response error")
				assert.Equal(t, protocol.ErrorCode(jsonrpc2.CodeInvalidParams), respErr.Code)
				assert.Equal(t, "missing workspace path", respErr.Message)
			},
		},
		{
			name:   "workspace path does not exist",
			params: &protocol.InitializeParams{WorkspacePath: defaultWorkspace},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err, "Initialize must reject a nonexistent workspace path")
				var respErr protocol.ResponseError
				require.ErrorAs(t, err, &respErr, "error must be a protocol response error")
				assert.Equal(t, protocol.ErrorCode(jsonrpc2.CodeInvalidParams), respErr.Code)
				assert.Equal(t, "workspace path doesn't exist", respErr.Message)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// prepare workspace
			fs := afero.NewMemMapFs()
			if tt.setup != nil {
				tt.setup(t, fs)
			}

			h := golang.NewPluginHandler(fs)
			res, err := h.Initialize(t.Context(), tt.params)

			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err, "Initialize should not return an error")
			}
			if tt.checkResult != nil {
				tt.checkResult(t, res)
			}
		})
	}
}

func TestBuild(t *testing.T) {
	t.Parallel()

	fs := afero.NewMemMapFs()
	h := golang.NewPluginHandler(fs)

	require.NotNil(t, h.Build, "build handler must be wired")

	result, err := h.Build(t.Context(), &protocol.BuildParams{DistDir: "/tmp/goship-dist"})
	require.NoError(t, err, "Build should not return an error")
	require.Equal(t, &protocol.BuildResult{}, result)
}
