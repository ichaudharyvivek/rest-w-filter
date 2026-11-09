package observability

import (
	"fmt"
	"strings"

	"github.com/rs/zerolog"
	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/errorsx"
)

type Config struct {
	OTLP      OTLP
	Logging   Logging
	Metrics   Metrics
	Tracing   Tracing
	Profiling Profiling
}

type OTLP struct {
	Endpoint       string
	Environment    string
	ServiceName    string
	ServiceVersion string
}

type Logging struct {
	Level string
}

type Metrics struct {
	Enabled bool
}

type Tracing struct {
	Enabled     bool
	SampleRatio *float64
}

type Profiling struct {
	Enabled       bool
	BasicAuthUser string
	BasicAuthPass string
}

func (c *Config) Validate() error {
	if strings.TrimSpace(c.OTLP.ServiceName) == "" {
		return errorsx.New("service name is required")
	}

	if c.Tracing.Enabled || c.Metrics.Enabled {
		if strings.TrimSpace(c.OTLP.Endpoint) == "" {
			return errorsx.New("OTLP endpoint is required when tracing or metrics are enabled")
		}
	}

	if c.Logging.Level != "" {
		if _, err := zerolog.ParseLevel(c.Logging.Level); err != nil {
			return errorsx.Wrap(err, fmt.Sprintf("invalid logging level: %s", c.Logging.Level))
		}
	}

	if c.Tracing.SampleRatio != nil {
		ratio := *c.Tracing.SampleRatio
		if ratio < 0.0 || ratio > 1.0 {
			return errorsx.New(fmt.Sprintf("tracing sample ratio must be between 0 and 1, got: %f", ratio))
		}
	}

	if c.Profiling.Enabled {
		noUser := strings.TrimSpace(c.Profiling.BasicAuthUser) == ""
		noPass := strings.TrimSpace(c.Profiling.BasicAuthPass) == ""
		if noUser || noPass {
			return errorsx.New("profiling needs BasicAuthUser and BasicAuthPass when enabled")
		}
	}

	return nil
}

func (c *Config) isTracingEnabled() bool {
	return c.Tracing.Enabled && strings.TrimSpace(c.OTLP.Endpoint) != ""
}

func (c *Config) isMetricsEnabled() bool {
	return c.Metrics.Enabled && strings.TrimSpace(c.OTLP.Endpoint) != ""
}
