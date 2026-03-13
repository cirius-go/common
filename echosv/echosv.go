package echosv

import (
	"fmt"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/labstack/gommon/log"
)

// Config represents the configuration for HTTP server.
type Config struct {
	Debug             bool `envconfig:"DEBUG"`
	Port              int  `envconfig:"PORT"`
	ReadHeaderTimeout int  `envconfig:"READ_HEADER_TIMEOUT"`
	ReadTimeout       int  `envconfig:"READ_TIMEOUT"`
	WriteTimeout      int  `envconfig:"WRITE_TIMEOUT"`
	IdleTimeout       int  `envconfig:"IDLE_TIMEOUT"`
	MiddlewareConfig  `envconfig:"-"`
}

func (h *Config) fillDefaults() {
	if h.ReadHeaderTimeout == 0 {
		h.ReadHeaderTimeout = 10 // seconds
	}
	if h.ReadTimeout == 0 {
		h.ReadTimeout = 30 // seconds
	}
	if h.WriteTimeout == 0 {
		h.WriteTimeout = 30 // seconds
	}
	if h.IdleTimeout == 0 {
		h.IdleTimeout = 60 // seconds
	}
}

// MiddlewareConfig represents the configuration for middleware.
type MiddlewareConfig struct {
	Secure    middleware.SecureConfig
	BodyLimit middleware.BodyLimitConfig
	CORS      middleware.CORSConfig
	Gzip      middleware.GzipConfig
}

// ContextTimeout represents the default timeout for a request in seconds.
const ContextTimeout = 30

// New creates new echo server with config.
func New(cfg *Config) *echo.Echo {
	cfg.fillDefaults()
	e := echo.New()

	e.Server.Addr = fmt.Sprintf(":%d", cfg.Port)
	e.Server.ReadHeaderTimeout = time.Duration(cfg.ReadHeaderTimeout) * time.Second
	e.Server.ReadTimeout = time.Duration(cfg.ReadTimeout) * time.Second
	e.Server.WriteTimeout = time.Duration(cfg.WriteTimeout) * time.Second

	e.Use(
		middleware.Recover(),
		middleware.RequestLogger(),
		middleware.ContextTimeoutWithConfig(middleware.ContextTimeoutConfig{
			Timeout: time.Duration(ContextTimeout) * time.Second,
		}),
	)
	e.HideBanner = true

	e.Debug = cfg.Debug
	if e.Debug {
		e.Logger.SetLevel(log.DEBUG)
	} else {
		e.Logger.SetLevel(log.INFO)
	}

	return e
}
