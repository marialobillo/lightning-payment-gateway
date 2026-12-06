# Design

## Context

Empty repo with `go.mod` (`github.com/marialobillo/lightning-payment-gateway`, Go 1.27.1) and empty folders with `.gitkeep`. Stack from CLAUDE.md: stdlib `net/http` with ServeMux, Postgres 16 with `pgx/v5`, `golang-migrate`, `log/slog`. See proposal.md for scope.

## Goals / Non-Goals

**Goals:**
- `docker compose up` gives a working API and Postgres.
- A `/healthz` that really checks the database.
- One check command (`make check`) shared by local work and CI.

**Non-Goals:**
- Metrics, tracing, real schema.
- Production-ready Docker setup (secrets management, TLS).

## Decisions

### 1. Migrations run with the `migrate/migrate` image
`make migrate` runs the official `migrate/migrate` Docker image against the compose network, reading `migrations/`. No Go dependency.
Discarded: `golang-migrate` as a library run at API startup. It teaches more about startup races (two instances migrating at once), but adds a dependency and ties schema changes to app start.

### 2. Config from environment variables
`internal/platform/config` reads `DATABASE_URL`, `HTTP_ADDR` and `LOG_LEVEL` with `os.Getenv` into a `Config` struct, once, at startup.
- `DATABASE_URL` has a password. The `Config` is never logged whole and never goes into an error message. Startup logs list only non-secret fields.
- Errors name the variable (for example `DATABASE_URL is empty`), never its value.
- Errors that come from parsing or connecting with pgx are wrapped so they do not carry the connection string.

Discarded: a config library. It is a dependency for three variables.

### 3. Logger
`log/slog` with a JSON handler, built in `internal/platform/logger`. The level comes from config. The logger is passed as a parameter.

### 4. Postgres connection
`pgxpool.Pool` created in `internal/platform/db`.

### 5. Health handler
- Lives in `cmd/api/health.go`.
- It depends on an interface with one method, `Ping(ctx context.Context) error`, defined in that file, where it is used. `*pgxpool.Pool` satisfies it.
- It calls `Ping` with `context.WithTimeout` (2 seconds).
- Ping ok: 200. Ping fails or times out: 503.
- The body only says the status (ok or unavailable). No error text, no connection details.

Tests use a fake `Ping` (table-driven: ok, error, slow).
Discarded: passing `*pgxpool.Pool` directly. It forces tests against a real Postgres.

### 6. No mutable global state
Config, logger and pool are created in `main` and passed down as parameters. Added to CLAUDE.md as a rule.

### 7. HTTP server
`cmd/api/main.go` builds an `http.Server` with `ReadHeaderTimeout` (5 seconds) and a ServeMux. On SIGINT/SIGTERM it calls `Shutdown` with a context timeout (10 seconds), then closes the pool. *Addition beyond the issue.*

### 8. Dockerfile and `.dockerignore`
Multi-stage: build with the Go image, run a static binary in a small image. The Go version comes from `go.mod`. *The Dockerfile is derived from the acceptance criteria. `.dockerignore` is an addition.*

### 9. Compose
- Postgres 16 with a `pg_isready` healthcheck.
- The API uses `depends_on` with `condition: service_healthy`.
- Prometheus and Grafana are commented-out blocks. The API does not depend on them.

### 10. Makefile and CI
- `test`: `go test -race ./...`
- `lint`: `go vet ./...` and `test -z "$(gofmt -l .)"`, so it fails when a file is not formatted.
- `check`: build, vet, test, lint.
- CI runs `make check`, with `actions/setup-go` using `go-version-file: go.mod`.

## Risks / Trade-offs

- [Go 1.27.1 image or setup-go version not available] → use `go.mod` as the single source of the version in Dockerfile and CI.
- [API starts before Postgres is ready] → compose healthcheck plus `service_healthy`. The API also fails fast if it cannot connect.
- [pgx errors may include the connection string] → wrap them without the original text, and cover it with a test.
- [`-race` needs cgo and makes the CI slower] → accepted. The CI image has a C toolchain, and the project is small.
