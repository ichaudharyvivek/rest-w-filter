package config

import (
	"net"
	"net/url"
	"strconv"
	"time"
)

type Config struct {
	Base          Base          `envPrefix:"BASE_"`
	Server        Server        `envPrefix:"SERVER_"`
	Database      Database      `envPrefix:"DATABASE_"`
	Observability Observability `envPrefix:"OBSERVABILITY_"`
}

type Base struct {
	LogLevel    string `env:"LOG_LEVEL" envDefault:"info" validate:"oneof=trace debug info warn error fatal"`
	Environment string `env:"ENVIRONMENT" envDefault:"development"`
	ServiceName string `env:"SERVICE_NAME" envDefault:"rest-w-filter"`
}

type Server struct {
	Port              string        `env:"PORT" envDefault:"8080"`
	ReadTimeout       time.Duration `env:"READ_TIMEOUT" envDefault:"15s"`
	WriteTimeout      time.Duration `env:"WRITE_TIMEOUT" envDefault:"15s"`
	IdleTimeout       time.Duration `env:"IDLE_TIMEOUT" envDefault:"60s"`
	CORSAllowedOrigin []string      `env:"CORS_ALLOWED_ORIGINS"`
}

type Database struct {
	Host     string `env:"HOST" envDefault:"localhost"`
	Port     int    `env:"PORT" envDefault:"5432"`
	User     string `env:"USER,required,notEmpty"`
	Password string `env:"PASSWORD,required,notEmpty"`
	DBName   string `env:"DB_NAME,required,notEmpty"`
	SSLMode  string `env:"SSL_MODE" envDefault:"disable"`
}

type Observability struct {
	OTLP      OTLP      `envPrefix:"OTLP_"`
	Tracing   Tracing   `envPrefix:"TRACING_"`
	Metrics   Metrics   `envPrefix:"METRICS_"`
	Profiling Profiling `envPrefix:"PROFILING_"`
}

type OTLP struct {
	Endpoint string `env:"ENDPOINT"`
}

type Tracing struct {
	Enabled     bool     `env:"ENABLED"`
	SampleRatio *float64 `env:"SAMPLE_RATIO" validate:"omitempty,gte=0,lte=1"`
}

type Metrics struct {
	Enabled bool `env:"ENABLED"`
}

type Profiling struct {
	Enabled       bool   `env:"ENABLED"`
	BasicAuthUser string `env:"BASIC_AUTH_USER" validate:"required_if=Enabled true"`
	BasicAuthPass string `env:"BASIC_AUTH_PASS" validate:"required_if=Enabled true"`
}

// DSN returns a connection URL so credentials containing spaces or quotes are
// escaped correctly.
func (c Database) DSN() string {
	query := url.Values{}
	query.Set("sslmode", c.SSLMode)
	query.Set("TimeZone", "UTC")

	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.User, c.Password),
		Host:     net.JoinHostPort(c.Host, strconv.Itoa(c.Port)),
		Path:     "/" + c.DBName,
		RawQuery: query.Encode(),
	}
	return u.String()
}
