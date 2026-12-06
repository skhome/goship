package golang

import (
	"errors"
	"fmt"
)

var (
	errEmptyGoos         = errors.New("empty goos")
	errEmptyGoarch       = errors.New("empty goarch")
	errGoarch386Variants = errors.New("goarch 386 does not support architecture variants")
)

// ValidationError describes a single invalid property of the plugin configuration.
type ValidationError struct {
	// Field identifies the offending property, e.g. "builds[0].goos[1]".
	Field string
	// Problem describes what is wrong with the property.
	Problem string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Problem)
}

// validationErrorf builds a ValidationError for the given field path and
// problem description.
func validationErrorf(field, format string, args ...any) ValidationError {
	return ValidationError{
		Field:   field,
		Problem: fmt.Sprintf(format, args...),
	}
}
