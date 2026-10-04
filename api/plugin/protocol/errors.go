package protocol

import "errors"

type ResponseError struct {
	// Code indicates the error type that occurred.
	Code int `json:"code"`
	// Message provides a short description of the error.
	Message string `json:"message"`
	// Data contains additional information about the error.
	Data any `json:"data,omitempty"`
}

func (e ResponseError) Error() string {
	return e.Message
}

// ErrorCode is a numeric code that indicates the type of error that occurred.
type ErrorCode int

const (
	ErrUnknownProtocolError ErrorCode = 1
	ErrInitializeError      ErrorCode = -32002
)

var ErrNotInitialized = errors.New("plugin not initialized")
