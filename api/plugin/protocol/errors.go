package protocol

type ResponseError struct {
	// Code indicates the error type that occurred.
	Code ErrorCode `json:"code"`
	// Message provides a short description of the error.
	Message string `json:"message"`
	// Data contains additional information about the error.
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
	ErrorCodeUnknownProtocol    ErrorCode = 1
	ErrorCodeNotInitialized     ErrorCode = -32002
	ErrorCodeShutdownInProgress ErrorCode = -32003
)

var (
	ErrNotInitialized     = NewResponseError(ErrorCodeNotInitialized, "plugin not initialized", nil)
	ErrShutdownInProgress = NewResponseError(ErrorCodeShutdownInProgress, "plugin shutdown in progress", nil)
)
