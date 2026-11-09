package app

import (
	"context"
	"github.com/ichaudharyvivek/rest-w-filter/backend/internal/config"
	database "github.com/ichaudharyvivek/rest-w-filter/backend/internal/platform/postgres"
	"time"

	"github.com/ichaudharyvivek/rest-w-filter/backend/pkg/errorsx"
	obs "github.com/ichaudharyvivek/rest-w-filter/backend/pkg/observability"
)

const obsTimeout = 5 * time.Second

type Runner interface {
	Name() string
	Run(ctx context.Context) error
}

func Run(ctx context.Context, version string, components []string) error {
	cfg, err := config.Load()
	if err != nil {
		return errorsx.Wrap(err, "failed to load config")
	}

	shutdown, err := obs.Init(ctx, obsConfig(cfg, version))
	if err != nil {
		return errorsx.Wrap(err, "failed to start observability")
	}
	defer func() {
		c, cancel := context.WithTimeout(context.WithoutCancel(ctx), obsTimeout)
		defer cancel()
		if err := shutdown(c); err != nil {
			obs.Log(c).Warn().Err(err).Msg("failed to shutdown observability")
		}
	}()

	db, err := database.New(ctx, cfg.Database)
	if err != nil {
		return errorsx.Wrap(err, "failed to connect to database")
	}

	runners, err := getRunners(cfg, db, components)
	if err != nil {
		return errorsx.Wrap(err, "failed to select components")
	}

	return start(ctx, runners)
}

func obsConfig(cfg *config.Config, version string) obs.Config {
	o := cfg.Observability
	return obs.Config{
		OTLP: obs.OTLP{
			Endpoint:       o.OTLP.Endpoint,
			Environment:    cfg.Base.Environment,
			ServiceName:    cfg.Base.ServiceName,
			ServiceVersion: version,
		},
		Logging: obs.Logging{
			Level: cfg.Base.LogLevel,
		},
		Metrics: obs.Metrics{
			Enabled: o.Metrics.Enabled,
		},
		Tracing: obs.Tracing{
			Enabled:     o.Tracing.Enabled,
			SampleRatio: o.Tracing.SampleRatio,
		},
		Profiling: obs.Profiling{
			Enabled:       o.Profiling.Enabled,
			BasicAuthUser: o.Profiling.BasicAuthUser,
			BasicAuthPass: o.Profiling.BasicAuthPass,
		},
	}
}
