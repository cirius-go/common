package apperror

import (
	"errors"
	"fmt"
)

// DetailError represents a detailed error that can be used for validation
// errors or other errors that require more information than just a code.
type DetailError struct {
	Location string
	Value    any
	Code     string
}

// Error implements the error interface.
func (d *DetailError) Error() string {
	return fmt.Sprintf("%s: %s (value: %v)", d.Location, d.Code, d.Value)
}

// Is checks if the given error is a DetailError with the same location and
// code.
func (d *DetailError) Is(target error) bool {
	if target == nil {
		return false
	}

	var t *DetailError
	if errors.As(target, &t) {
		return d.Location == t.Location && d.Code == t.Code
	}

	return false
}

// NewDetailError creates a new DetailError with the given location, value, and
// code.
func NewDetailError(location string, value any, code string) *DetailError {
	return &DetailError{
		Location: location,
		Value:    value,
		Code:     code,
	}
}
