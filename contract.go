package common

import (
	"context"
	"io/fs"
	"strings"
	"text/template"

	"github.com/go-playground/validator/v10"
)

// Logger defines the contract for a logging mechanism.
type Logger interface {
	// Info logs an informational message.
	Info(msg string, args ...any)
	// Infof logs a formatted informational message.
	Infof(format string, args ...any)
	// Warn logs a warning message.
	Warn(msg string, args ...any)
	// Warnf logs a formatted warning message.
	Warnf(format string, args ...any)
	// Debug logs a debug message.
	Debug(msg string, args ...any)
	// Debugf logs a formatted debug message.
	Debugf(format string, args ...any)
	// Error logs an error message.
	Error(msg string, args ...any)
	// Errorf logs a formatted error message.
	Errorf(format string, args ...any)
	// With adds contextual information to the logger.
	With(args ...any) Logger
	// WithLogLevel with a specific log level.
	WithLogLevel(level int) Logger
	// LogLevel gets the current log level.
	LogLevel() int
	// Printf logs a formatted message (generic).
	Printf(format string, args ...any)
}

// EnvLoader defines a function type for loading environment variables.
type EnvLoader func(ctx context.Context) error

// I18nParam represents parameters for internationalization.
type I18nParam struct {
	MessageID    string
	TemplateData any
	PluralCount  any
	Funcs        template.FuncMap
}

// I18n defines the contract for international mechanisms.
type I18n interface {
	// Localize localizes a message based on the provided language tag and configuration.
	Localize(langTag string, param I18nParam) string
	// RegisterUnmarshalFunc registers a custom unmarshal function for message files.
	RegisterUnmarshalFunc(name string, fn func(data []byte, v any) error)
	// LoadMessageFile loads message files from the given filesystem at the specified path.
	LoadMessageFile(fsys fs.FS, path ...string) error
}

// ValidatorError represents the error type for validation errors.
type ValidatorErrors[T error] []T

// Error implements error.
func (ve ValidatorErrors[T]) Error() string {
	sb := strings.Builder{}
	for _, err := range ve {
		sb.WriteString(err.Error())
		sb.WriteString("\n")
	}
	return sb.String()
}

// Validator defines the contract for data validation mechanisms.
type Validator[T error] interface {
	// Struct validates the given struct based on defined tags.
	Struct(s any) ValidatorErrors[T]
	// Var validates a variable against the provided tag.
	Var(s any, tag string) ValidatorErrors[T]
	// RegisterValidation registers a custom validation function for a specific tag.
	RegisterValidation(tag string, fn validator.Func, callValidationEvenIfNull ...bool) error
}

// Error represents a generic error interface that can be used across
// the application.
type Error[E error] interface {
	error
	WithInternal(err error) E
	WithDetails(details ...error) E
	Unwrap() error
	Is(target error) bool
}
