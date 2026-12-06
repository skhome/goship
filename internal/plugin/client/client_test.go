package client

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/sourcegraph/jsonrpc2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type errorCallConnection struct {
	err error
}

var _ jsonrpc2.JSONRPC2 = (*errorCallConnection)(nil)

func (c *errorCallConnection) Call(_ context.Context, _ string, _, _ any, _ ...jsonrpc2.CallOption) error {
	return c.err
}

func (c *errorCallConnection) Notify(_ context.Context, _ string, _ any, _ ...jsonrpc2.CallOption) error {
	return nil
}

func (c *errorCallConnection) Close() error { return nil }

func TestClientCallErrorTranslation(t *testing.T) {
	t.Parallel()

	rawData := func(v any) *json.RawMessage {
		b, err := json.Marshal(v)
		require.NoError(t, err)
		raw := json.RawMessage(b)
		return &raw
	}

	tests := []struct {
		name       string
		connErr    error
		checkError func(t *testing.T, err error)
	}{
		{
			name:    "connection error passes through unchanged",
			connErr: errors.New("boom"), //nolint:err113 // test fixture
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				assert.Equal(t, "boom", err.Error())
			},
		},
		{
			name:    "rpc error without data drops the code",
			connErr: &jsonrpc2.Error{Code: jsonrpc2.CodeInvalidParams, Message: "invalid plugin configuration"},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				assert.Equal(t, "invalid plugin configuration", err.Error())
				assert.NotContains(t, err.Error(), "jsonrpc2")
			},
		},
		{
			name:    "rpc error with string data is appended to the message",
			connErr: &jsonrpc2.Error{Code: jsonrpc2.CodeInvalidParams, Message: "invalid plugin configuration", Data: rawData(`goos[0]: unsupported goos "snoopi"`)},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				assert.Equal(t, `invalid plugin configuration: goos[0]: unsupported goos "snoopi"`, err.Error())
			},
		},
		{
			name:    "rpc error with non-string data falls back to the message",
			connErr: &jsonrpc2.Error{Code: jsonrpc2.CodeInvalidParams, Message: "invalid plugin configuration", Data: rawData(map[string]string{"field": "goos"})},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				assert.Equal(t, "invalid plugin configuration", err.Error())
			},
		},
		{
			name:    "wrapped rpc error is translated",
			connErr: &jsonrpc2.Error{Code: jsonrpc2.CodeInvalidParams, Message: "invalid plugin configuration", Data: rawData(`goos[0]: unsupported goos "snoopi"`)},
			checkError: func(t *testing.T, err error) {
				err = errors.Join(errors.New("outer"), err) //nolint:err113 // test fixture
				require.Error(t, err)
				assert.Contains(t, err.Error(), `invalid plugin configuration: goos[0]: unsupported goos "snoopi"`)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := NewClient(nil, WithConnection(&errorCallConnection{err: tt.connErr}))
			err := c.Call(t.Context(), "initialize", nil, nil)
			require.Error(t, err)
			tt.checkError(t, err)
		})
	}
}

func TestClientCallNotConnected(t *testing.T) {
	t.Parallel()

	c := NewClient(nil)
	err := c.Call(t.Context(), "initialize", nil, nil)
	require.ErrorIs(t, err, ErrNotConnected)
}
