package loggorm

import (
	"time"

	"github.com/cirius-go/common"
	"github.com/cirius-go/common/logger"

	gormlogger "gorm.io/gorm/logger"
)

// logWriter wraps common.Logger to implement gorm/logger.Interface.
type logWriter struct {
	silent bool
	inner  common.Logger
}

// Printf implements logger.Writer.
func (g *logWriter) Printf(msg string, args ...any) {
	if g.silent {
		return
	}
	g.inner.Printf(msg, args...)
}

func convertLogLevel(level int) gormlogger.LogLevel {
	switch level {
	case int(logger.LevelWarn):
		return gormlogger.Warn
	case int(logger.LevelError):
		return gormlogger.Error
	default:
		return gormlogger.Info
	}
}

var _ gormlogger.Writer = (*logWriter)(nil)

// Config holds configuration for GormLogger.
type Config struct {
	Silent                    bool
	Logger                    common.Logger
	SlowThreshold             time.Duration
	IgnoreRecordNotFoundError bool
	Colorful                  bool
	ParameterizedQueries      bool
}

// New creates a new GormLogger instance.
func New(cfg Config) gormlogger.Interface {
	if cfg.Logger == nil {
		panic("Logger cannot be nil")
	}
	lw := &logWriter{
		silent: cfg.Silent,
		inner:  cfg.Logger,
	}
	if cfg.SlowThreshold == 0 {
		cfg.SlowThreshold = 200 * time.Millisecond
	}
	return gormlogger.New(lw, gormlogger.Config{
		SlowThreshold:             cfg.SlowThreshold, // default 200ms
		LogLevel:                  convertLogLevel(cfg.Logger.LogLevel()),
		Colorful:                  cfg.Colorful,
		IgnoreRecordNotFoundError: cfg.IgnoreRecordNotFoundError,
		ParameterizedQueries:      cfg.ParameterizedQueries,
	})
}
