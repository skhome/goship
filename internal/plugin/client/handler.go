package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/sourcegraph/jsonrpc2"

	"github.com/skhome/goship/api/plugin/protocol"
)

// Handler defines the interface for handling JSON-RPC requests from the plugin in the client.
type Handler interface {
	// Handle processes a JSON-RPC request with the given method and parameters.
	Handle(ctx context.Context, method string, params *json.RawMessage) (result any, validMethod, validParams bool, err error)
}

func (c *Client) newHandler() jsonrpc2.Handler {
	return jsonrpc2.HandlerWithError(c.handle)
}

func (c *Client) handle(ctx context.Context, _ *jsonrpc2.Conn, request *jsonrpc2.Request) (any, error) {
	c.log.DebugContext(ctx, "received message", slog.String("method", request.Method), slog.Any("id", request.ID))
	result, isValidMethod, isValidParams, err := c.handler.Handle(ctx, request.Method, request.Params)
	if !isValidMethod {
		return nil, &jsonrpc2.Error{
			Code:    jsonrpc2.CodeMethodNotFound,
			Message: fmt.Sprintf("method %q not supported", request.Method),
		}
	}
	if !isValidParams {
		var message string
		if err != nil {
			message = err.Error()
		}
		return nil, &jsonrpc2.Error{
			Code:    jsonrpc2.CodeInvalidParams,
			Message: message,
		}
	}
	if err != nil {
		if re, ok := errors.AsType[*protocol.ResponseError](err); ok {
			data, me := json.Marshal(re.Data)
			if me != nil {
				return nil, &jsonrpc2.Error{
					Code:    jsonrpc2.CodeInvalidRequest,
					Message: fmt.Sprintf("failed to marshal error data: %v", me),
				}
			}
			dataRaw := json.RawMessage(data)
			return nil, &jsonrpc2.Error{
				Code:    int64(re.Code),
				Message: re.Message,
				Data:    &dataRaw,
			}
		}
		return nil, &jsonrpc2.Error{
			Code:    jsonrpc2.CodeInvalidRequest,
			Message: err.Error(),
		}
	}
	return result, nil
}
