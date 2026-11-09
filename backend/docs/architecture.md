# Service Architecture

This describes what the repo does today, taken from the code, plus a short list of decisions that are intended but not built. It replaces `go-micro-guide.md`, `layer.txt` and `echo-http.md` (now in `backend/tmp/`). Filtering is in `filter.md`.

## 1. Principle

A service is a set of small runners (the HTTP server today; consumers later) started and supervised together, wired with plain constructor injection. No DI framework, no global state.

## 2. Layout (as in the repo)

```
backend/
├── cmd/
│   ├── service/main.go          entry point
│   └── migrate/                 goose migrations runner
├── internal/
│   ├── app/                     composition root: app.go (Run), runner.go (build, select, start)
│   ├── config/                  env-based config (load.go, config.go)
│   ├── domain/                  entities, field constants, list params
│   ├── service/                 business logic
│   ├── repository/              data access
│   ├── platform/database/       DB connection
│   └── transport/http/
│       ├── server.go, router.go chi server and routes
│       ├── handler/             decode, call service, encode
│       ├── dto/                 request and response shapes
│       └── helpers/             shared request parsing
├── pkg/
│   ├── errorsx/                 errors with stack traces
│   ├── httpx/                   JSON responses, request decoding and validation, query param helpers
│   ├── observability/           logging, tracing, metrics, profiling
│   └── filter/                  filter AST (see filter.md)
├── migrations/                  SQL migrations (embedded)
└── deployments/                 Dockerfile, dev docker-compose
```

Dependency direction: `transport → service → repository`. `domain` is imported by all layers. The service defines the repository interface it needs, and the handler defines the service interface it needs (consumer-side interfaces; see `AssetService` in `handler/asset.go`).

## 3. Startup and lifecycle

`app.Run` (`internal/app/app.go`):

1. Load config (`config.Load`).
2. Start observability; shut it down on exit with a bounded timeout that survives cancellation.
3. Connect to the database.
4. Select runners (`getRunners`), then `start` them.

```go
type Runner interface {
    Name() string
    Run(ctx context.Context) error
}
```

- `build` constructs repositories, services and handlers and returns the runners. Today that is one HTTP server with the health and asset handlers.
- Component selection: `cmd/service` takes `-components` (default `all`, comma-separated). `all` selects every runner; otherwise a name matches a runner by exact name or by prefix before a dot. An unknown name fails at boot. The flag help lists `api | kafka | rmq | <group>.<name>`; only the HTTP server exists today, and its `Name()` is in `transport/http/server.go`.
- `start` runs each runner in an `errgroup`. One runner failing cancels the context for the others.
- Handlers implement `RegisterRoutes(chi.Router)` (the `RouteRegistrar` interface) and are passed to the HTTP server. Each handler registers its own path prefix; `AssetHandler` uses `/api/v1/assets`.

## 4. Conventions

- Router: `go-chi/chi`. (`echo-http.md` described Echo; Echo is not used.)
- Errors: `pkg/errorsx` for wrapping with stack traces; `errorsx.As`/`Is` instead of the standard package.
- Request validation: `httpx.DecodeAndValidate` decodes a JSON body and validates it with `go-playground/validator`; failures come back as `httpx.FieldErrors`. Query, path and header values use `httpx.QueryParam`, `PathParam`, `Header` (zero value on missing or invalid input, so use them only where that is acceptable).
- Config: environment variables (`caarlos0/env`, `.env` for local development via `godotenv`; see `.env.example`).
- Observability: `pkg/observability` with OpenTelemetry and zerolog.
- Migrations: goose, run as a separate command (`cmd/migrate`), not at service start.
- Persistence: the repository is built from the database handle created in `platform/database`. `app/runner.go` imports `gorm.io/gorm`; `go.mod` also lists `jackc/pgx`. Confirm which one the repository is meant to use before writing new queries.

## 5. Intended, not built

Carried over from the earlier boilerplate guide; none of this exists in the repo yet.

| Item                         | Intent                                                                                                                                                                                   |
| ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Kafka and RabbitMQ consumers | Same runner interface, enabled by config, calling the same service methods as HTTP. Handlers should be idempotent; use manual ack/commit, bounded in-flight work, retry then dead-letter |
| Health endpoints             | Liveness and readiness on a separate internal port so they bypass auth and public ingress. `handler/health.go` exists; readiness checks and the separate port are not confirmed          |
| Error mapping                | Service returns domain errors wrapped with `%w`; one place maps `errors.Is` to status codes (RFC 7807 problem+json is the stated target)                                                 |
| Config validation            | Validate at boot and crash on bad config so a misconfigured instance never becomes ready                                                                                                 |

## 6. Decisions to keep

1. Runners plus `errgroup` instead of a DI framework: small, explicit, debuggable.
2. Migrations run as a separate step, not at startup, so replicas booting together do not race.
3. Optional components are runners chosen at start, not build tags: one binary and one image for every deployment shape.
4. Everything lives under `internal/` except genuinely reusable packages in `pkg/`. Code shared across microservices belongs in a separate shared module, not copied.
