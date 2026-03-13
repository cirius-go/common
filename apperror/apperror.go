package apperror

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/cirius-go/common"
)

// Predefined error codes | prefixes.
const (
	UnknownCode       = "unknown"
	UnknownLocation   = "unknown"
	ErrorPrefix       = "error"
	DomainPrefix      = "domain"
	ApplicationPrefix = "application"
	InfraPrefix       = "infra"
)

// AppError represents an application error.
type AppError struct {
	Code     string
	internal error
	Details  []*DetailError
}

// Error implements the error interface using a pointer receiver.
func (e *AppError) Error() string {
	if e.internal == nil {
		return e.Code
	}
	if len(e.Details) == 0 {
		return fmt.Sprintf("%s: %s", e.Code, e.internal.Error())
	}
	return fmt.Sprintf("%s: %s (details: %v)", e.Code, e.internal.Error(), e.Details)
}

// WithInternal clones the error and sets the internal cause.
// Returning a pointer preserves the type identity across your app.
func (e *AppError) WithInternal(err error) *AppError {
	return &AppError{
		Code:     e.Code,
		Details:  slices.Clone(e.Details),
		internal: err,
	}
}

// WithDetails clones the error and appends details.
func (e *AppError) WithDetails(details ...error) *AppError {
	newDetails := make([]*DetailError, 0, len(details))
	for _, d := range details {
		if d == nil {
			continue
		}

		switch v := d.(type) {
		case *DetailError:
			newDetails = append(newDetails, v)
		case common.ValidatorErrors[*DetailError]:
			newDetails = append(newDetails, v...)
		default:
			newDetails = append(newDetails, &DetailError{
				Location: UnknownLocation,
				Value:    nil,
				Code:     d.Error(),
			})
		}
	}
	return &AppError{
		Code:     e.Code,
		Details:  append(slices.Clone(e.Details), newDetails...),
		internal: e.internal,
	}
}

// Unwrap returns the underlying internal error.
func (e *AppError) Unwrap() error {
	return e.internal
}

// Is strictly compares the Code.
func (e *AppError) Is(target error) bool {
	if target == nil {
		return false
	}

	var t *AppError
	if errors.As(target, &t) {
		return e.Code == t.Code
	}

	return false
}

// Assert interface compliance at compile time.
var _ common.Error[*AppError] = (*AppError)(nil)

// NewDomain creates a new domain error.
func NewDomain[T ~string](code T) *AppError {
	return New(strings.Join([]string{ErrorPrefix, DomainPrefix, string(code)}, ":"))
}

// NewInfra creates a new infra error.
func NewInfra[T ~string](code T) *AppError {
	return New(strings.Join([]string{ErrorPrefix, InfraPrefix, string(code)}, ":"))
}

// NewApplication creates a new application error.
func NewApplication[T ~string](code T) *AppError {
	return New(strings.Join([]string{ErrorPrefix, ApplicationPrefix, string(code)}, ":"))
}

// New creates a new generic error.
func New[T ~string](code T) *AppError {
	return &AppError{
		Code:    string(code),
		Details: make([]*DetailError, 0),
	}
}
