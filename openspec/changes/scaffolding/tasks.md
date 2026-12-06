# Tasks

## 1. Postgres in compose

- [x] 1.1 Write `docker-compose.yml` with Postgres 16 and a `pg_isready` healthcheck, and Prometheus/Grafana as commented-out blocks. Verify `docker compose config` is valid and `docker compose up -d` leaves Postgres `healthy`.

## 2. Makefile

- [x] 2.1 Write the `Makefile` with `up`, `down`, `migrate`, `test` (`go test -race ./...`), `lint` (`go vet ./...` and `test -z "$(gofmt -l .)"`) and `check` (build, vet, test, lint). Verify `make up`, `make down`, `make test` and `make check` run.
- [x] 2.2 Verify `make lint` fails on an unformatted `.go` file (create a temporary one, check the non-zero exit, remove it).
- [x] 2.3 Edit `CLAUDE.md`: add the rule "no mutable global state, dependencies passed as parameters" and the `-race` flag for tests. Verify the diff only touches those two points.

## 3. Migration

- [x] 3.1 Add the empty example migration pair (`000001_init.up.sql` and `000001_init.down.sql`) in `migrations/`, and make `make migrate` run the `migrate/migrate` image against the compose Postgres. Verify `make migrate` exits 0, and exits 0 again when run a second time.

## 4. Go code

- [ ] 4.1 `internal/platform/config`: read `DATABASE_URL`, `HTTP_ADDR`, `LOG_LEVEL` with `os.Getenv`. Errors name the variable, not the value. Table-driven test for defaults, missing values, and that no error message contains the `DATABASE_URL` value. Verify with `go test ./internal/platform/...`.
- [x] 4.2 `internal/platform/logger`: build the `slog` JSON logger from the level in config. Table-driven test for the levels. Verify with `go test ./internal/platform/...`.
- [x] 4.3 `internal/platform/db`: create the `pgxpool.Pool`, and wrap errors so they do not carry the connection string. Verify it connects to the compose Postgres, and that a test with a wrong password gives an error without the password in it.
- [x] 4.4 `cmd/api/health.go`: `Ping(ctx) error` interface, handler with a 2 second timeout, 200 or 503, status-only body. Table-driven test with a fake: ok, error, slow. Verify the test also checks that the body has no error text. Run with `go test -race ./cmd/api/...`.
- [x] 4.5 `cmd/api/main.go`: load config, build logger, connect the pool, register `GET /healthz` on a ServeMux, run `http.Server` with `ReadHeaderTimeout`, and `Shutdown` with a context timeout on SIGINT/SIGTERM. Verify by running the API against the compose Postgres: `curl -i` on `/healthz` returns 200, and Ctrl+C stops it cleanly.

## 5. Dockerfile and API in compose

- [ ] 5.1 Write `.dockerignore` and a multi-stage `Dockerfile` that builds `cmd/api`. Verify `docker build .` succeeds and the image runs.
- [ ] 5.2 Add the API service to `docker-compose.yml` with `depends_on` on Postgres `service_healthy`. Verify `docker compose up` starts both and `GET /healthz` returns 200.
- [ ] 5.3 Verify `/healthz` returns 503 with no error details in the body after `docker compose stop postgres`.

## 6. CI

- [ ] 6.1 Write `.github/workflows/ci.yml`: on every PR, `actions/setup-go` with `go-version-file: go.mod`, then `make check`. Verify the workflow passes on the PR.

## 7. README

- [ ] 7.1 Update `README.md` with the CI badge and the commands to run the stack (`make up`, `make migrate`, `make check`). Verify the badge links to the workflow and the commands run as written.

## 8. Final check

- [ ] 8.1 Run `go build ./... && go vet ./... && go test ./...` and `make check`, and verify they pass.
- [ ] 8.2 From a clean checkout run `docker compose up` and verify `GET /healthz` returns 200.
- [ ] 8.3 Open the PR with `Closes #1` and a `## Design notes` section, and verify CI is green.
