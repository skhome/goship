package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/sourcegraph/jsonrpc2"

	"github.com/skhome/goship/api/plugin/protocol"
)

type Handler interface {
	Handle(ctx context.Context, method string, params *json.RawMessage) (result any, validMethod, validParams bool, err error)
}

func (s *Server) newHandler() jsonrpc2.Handler {
	return jsonrpc2.HandlerWithError(s.handle)
}

func (s *Server) handle(ctx context.Context, connection *jsonrpc2.Conn, request *jsonrpc2.Request) (any, error) {
	switch request.Method {
	case protocol.MethodExit:
		_, _, _, _ = s.handler.Handle(ctx, request.Method, request.Params)
		if err := connection.Close(); err != nil && !errors.Is(err, jsonrpc2.ErrClosed) {
			return nil, err
		}
		return nil, nil
	default:
		result, isValidMethod, isValidParams, err := s.handler.Handle(ctx, request.Method, request.Params)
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
}
