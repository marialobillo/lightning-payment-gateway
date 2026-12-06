# Spec Delta

## Purpose

Lets people and tools (Docker, load balancers, CI) know if the API is alive and if it can reach Postgres.

## ADDED Requirements

### Requirement: Health endpoint reports 200 when the database is reachable
The API SHALL expose `GET /healthz`. When the API can reach Postgres, it MUST answer with HTTP status 200.

#### Scenario: Database is up
- **WHEN** a client sends `GET /healthz` and Postgres answers
- **THEN** the API responds with status 200

### Requirement: Health endpoint reports failure when the database is not reachable
When the API cannot reach Postgres, `GET /healthz` MUST NOT answer 200. It SHALL answer with status 503.

#### Scenario: Database is down
- **WHEN** a client sends `GET /healthz` and Postgres does not answer
- **THEN** the API responds with status 503

### Requirement: Health check does not hang
The database check SHALL have a timeout, so `GET /healthz` always answers, even if Postgres is stuck.

#### Scenario: Database is stuck
- **WHEN** Postgres does not answer before the timeout
- **THEN** the API responds with status 503 and does not wait forever

### Requirement: Health response does not leak internals
The body of `GET /healthz` SHALL only say the status (ok or unavailable). It MUST NOT include connection strings, passwords, host names or raw database errors.

#### Scenario: Failure response body
- **WHEN** the database check fails
- **THEN** the response body contains no connection details or error text from the driver
