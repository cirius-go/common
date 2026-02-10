package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"

	"github.com/cirius-go/common"
)

// Level represents the level of logging.
// ENUM(Debug=-1,Info,Warn,Error)
//
//go:generate go-enum --marshal --values
type Level int

// Format represents the format of logging output.
// ENUM(JSON,Text)
//
//go:generate go-enum --marshal --values
type Format string

// Logger is an implementation of Logger using slog.
type Logger struct {
	output io.Writer
	level  Level
	format Format
	inner  *slog.Logger
}

// Printf implements common.Logger.
func (l *Logger) Printf(format string, args ...any) {
	switch l.level {
	case LevelDebug:
		l.Debugf(format, args...)
	case LevelInfo:
		l.Infof(format, args...)
	case LevelWarn:
		l.Warnf(format, args...)
	case LevelError:
		l.Errorf(format, args...)
	default:
		l.Infof(format, args...)
	}
}

// LogLevel implements common.Logger.
func (l *Logger) LogLevel() int {
	return int(l.level)
}

// WithLogLevel implements common.Logger.
func (l *Logger) WithLogLevel(level int) common.Logger {
	newL := New(l.output, l.format, Level(level))
	return newL
}

// Debugf implements common.Logger.
func (l *Logger) Debugf(format string, args ...any) {
	l.inner.Debug(fmt.Sprintf(format, args...))
}

// Errorf implements common.Logger.
func (l *Logger) Errorf(format string, args ...any) {
	l.inner.Error(fmt.Sprintf(format, args...))
}

// Infof implements common.Logger.
func (l *Logger) Infof(format string, args ...any) {
	l.inner.Info(fmt.Sprintf(format, args...))
}

// Warnf implements common.Logger.
func (l *Logger) Warnf(format string, args ...any) {
	l.inner.Warn(fmt.Sprintf(format, args...))
}

// Debug implements common.Logger.
func (l *Logger) Debug(msg string, args ...any) {
	l.inner.Debug(msg, args...)
}

// Info implements common.Logger.
func (l *Logger) Info(msg string, args ...any) {
	l.inner.Info(msg, args...)
}

// Warn implements common.Logger.
func (l *Logger) Warn(msg string, args ...any) {
	l.inner.Warn(msg, args...)
}

// Error implements common.Logger.
func (l *Logger) Error(msg string, args ...any) {
	l.inner.Error(msg, args...)
}

// With implements common.Logger.
func (l *Logger) With(args ...any) common.Logger {
	newL := New(l.output, l.format, l.level)

	newL.inner = l.inner.With(args...)
	return newL
}

var _ common.Logger = (*Logger)(nil)

// New creates a new logger that satisfies the common.Logger
// interface.
func New(output io.Writer, format Format, level Level) *Logger {
	l := &Logger{
		output: output,
		format: format,
		level:  level,
		inner:  NewSlogLogger(os.Stdout, format, level),
	}
	return l
}

func NewSlogLogger(output io.Writer, format Format, level Level) *slog.Logger {
	var (
		handler   slog.Handler
		slogLevel = slog.Level(level * 4)
	)
	switch format {
	case FormatJSON:
		handler = slog.NewJSONHandler(output, &slog.HandlerOptions{
			Level: slogLevel,
		})
	case FormatText:
		handler = slog.NewTextHandler(output, &slog.HandlerOptions{
			Level: slogLevel,
		})
	default:
		panic("unsupported logger format")
	}

	return slog.New(handler)
}

var (
	mu   sync.Mutex
	glob common.Logger = New(os.Stdout, FormatText, LevelInfo)
)

// Set sets the global logger instance.
func Set(l common.Logger) {
	if l == nil {
		glob.Errorf("set logger level to '%s' instead of set logger by nil", LevelInfo.String())
		return
	}

	mu.Lock()
	defer mu.Unlock()
	glob = l
}

// Get returns the global logger instance.
func Get() common.Logger {
	return glob
}

// Debugf logs a debug message using the global logger.
func Debugf(format string, args ...any) {
	glob.Debugf(format, args...)
}

// Errorf logs an error message using the global logger.
func Errorf(format string, args ...any) {
	glob.Errorf(format, args...)
}

// Infof logs an informational message using the global logger.
func Infof(format string, args ...any) {
	glob.Infof(format, args...)
}

// Warnf logs a warning message using the global logger.
func Warnf(format string, args ...any) {
	glob.Warnf(format, args...)
}

// Debug logs a debug message using the global logger.
func Debug(msg string, args ...any) {
	glob.Debug(msg, args...)
}

// Info logs an informational message using the global logger.
func Info(msg string, args ...any) {
	glob.Info(msg, args...)
}

// Warn logs a warning message using the global logger.
func Warn(msg string, args ...any) {
	glob.Warn(msg, args...)
}

// Error logs an error message using the global logger.
func Error(msg string, args ...any) {
	glob.Error(msg, args...)
}

// SetLogLevel sets the log level of the global logger.
func SetLogLevel(level int) {
	Set(glob.WithLogLevel(level))
}

// LogLevel gets the log level of the global logger.
func LogLevel() int {
	return glob.LogLevel()
}

// Printf prints a formatted message using the global logger.
func Printf(format string, args ...any) {
	glob.Printf(format, args...)
}
