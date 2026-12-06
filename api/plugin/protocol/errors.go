package protocol

import "github.com/sourcegraph/jsonrpc2"

// ResponseError represents an error response from the plugin protocol.
type ResponseError struct {
	// Code indicates the error type that occurred.
	Code ErrorCode `json:"code"`
	// Message provides a short description of the error.
	Message string `json:"message"`
	// Data contains additional information about the error. Plugins should put
	// human-readable details (e.g. a string describing the concrete problem) in
	// it; the host appends it to the message for user-facing error output.
	Data any `json:"data,omitempty"`
}

func NewResponseError(code ErrorCode, message string, data any) ResponseError {
	return ResponseError{code, message, data}
}

func (e ResponseError) Error() string {
	return e.Message
}

// ErrorCode is a numeric code that indicates the type of error that occurred.
type ErrorCode = int

const (
	// ErrorCodeNotInitialized is returned when a plugin receives a request before initialization.
	ErrorCodeNotInitialized ErrorCode = -32002
	// ErrorCodeShutdownInProgress is returned when a plugin receives a request after shutdown.
	ErrorCodeShutdownInProgress ErrorCode = -32003
)

var (
	ErrNotInitialized            = NewResponseError(ErrorCodeNotInitialized, "plugin not initialized", nil)
	ErrShutdownInProgress        = NewResponseError(ErrorCodeShutdownInProgress, "plugin shutdown in progress", nil)
	ErrVersionMethodNotSupported = NewResponseError(jsonrpc2.CodeMethodNotFound, "method "+MethodVersion+" not supoprted", nil)
	ErrBuildMethodNotSupported   = NewResponseError(jsonrpc2.CodeMethodNotFound, "method "+MethodBuild+" not supported", nil)
)
