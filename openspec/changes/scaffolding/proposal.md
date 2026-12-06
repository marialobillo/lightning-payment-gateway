# Proposal

## Why

The repo has empty folders and a `go.mod`, but nothing runs yet. Every later issue (payments, webhooks, outbox, ledger) needs a base: a database, migrations, an API that starts, and a CI that checks each PR. This is issue #1.

## What Changes

- `docker-compose.yml` with Postgres 16 and the API. Prometheus and Grafana are present only as commented-out blocks.
- `Dockerfile` for the API. *Derived from the acceptance criteria:* `docker compose up` must start the API, so the API needs an image.
- Migrations in `migrations/` in `golang-migrate` format, with one empty example migration. They run through the `migrate/migrate` Docker image from `make migrate` (no Go dependency).
- `Makefile` with the targets `up`, `down`, `migrate`, `test`, `lint` and `check`.
  - `test` runs `go test -race ./...`.
  - `lint` is `gofmt` + `go vet` and fails if any file is not formatted.
  - `check` runs build, vet, test and lint. CI calls `make check`.
- GitHub Actions workflow that runs the checks on every PR.
- `GET /healthz` in `cmd/api`: 200 when Postgres answers `Ping`, 503 when it does not. The ping has a timeout, and the body never includes error details.
- Config (environment variables), logger (`slog`, JSON) and Postgres connection (`pgxpool`) in `internal/platform`. The config is never logged whole and never appears in errors, because `DATABASE_URL` has a password.
- Rule in CLAUDE.md: no mutable global state, dependencies passed as parameters. Tests run with `-race`.
- Initial README with the CI badge.

Already done: `go mod init`, the folder structure and the `.gitkeep` files.

Out of scope: metrics, payments, webhooks, outbox, ledger, Lightning, and anything from issues #2 and later.

## Additions beyond issue #1

These are not in the issue. Each one is here because it is cheap now and annoying to add later.

- `http.Server` with `ReadHeaderTimeout`, and `Shutdown` with a context timeout. Why: a bare `http.ListenAndServe` has no timeouts and drops in-flight requests on stop.
- `.dockerignore`. Why: keeps `.git`, local files and build output out of the image and the build context.
- A fixed `/healthz` body that only says the status (ok or unavailable). Why: tests and tools can rely on it, and it cannot leak anything.

## Capabilities

### New Capabilities
- `health-check`: `GET /healthz` tells if the API is alive and can reach Postgres.
- `local-environment`: `docker compose up` starts Postgres and the API, and migrations can be applied with `make migrate`.
- `ci-checks`: every PR runs build, vet and test in GitHub Actions.

### Modified Capabilities
<!-- None. This is the first change in the project. -->

## Impact

- New files: `docker-compose.yml`, `Dockerfile`, `.dockerignore`, `Makefile`, `.github/workflows/ci.yml`, first file pair in `migrations/`, code in `internal/platform/` and `cmd/api/`, README update.
- Edited file: `CLAUDE.md` (global state rule and `-race`).
- New Go dependency: `github.com/jackc/pgx/v5`. Reason: Postgres driver chosen in CLAUDE.md. `database/sql` with a generic driver is not enough because later issues need pgx features (`SKIP LOCKED` polling, batching, `pgxpool`).
- `golang-migrate` is not a Go dependency: it only runs as a Docker image.
- No breaking changes. Nothing exists yet.
