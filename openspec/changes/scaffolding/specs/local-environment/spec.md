# Spec Delta

## Purpose

Gives a developer one command to start the local stack (Postgres and the API) and simple commands to manage it and the database migrations.

## ADDED Requirements

### Requirement: One command starts Postgres and the API
Running `docker compose up` SHALL start Postgres 16 and the API, and the API MUST answer `GET /healthz` with 200 once Postgres is ready.

#### Scenario: Fresh start
- **WHEN** a developer runs `docker compose up` on a clean checkout
- **THEN** Postgres and the API start, and `GET /healthz` on the API returns 200

### Requirement: Migrations can be applied from the repo
The repo SHALL contain SQL migrations in `migrations/` in the `golang-migrate` format (up and down files), including one empty example migration. `make migrate` MUST apply them to the local Postgres.

#### Scenario: Apply migrations
- **WHEN** Postgres is running and a developer runs `make migrate`
- **THEN** the example migration is applied and the command exits with code 0

#### Scenario: Apply migrations twice
- **WHEN** a developer runs `make migrate` again with nothing new to apply
- **THEN** the command exits with code 0 and changes nothing

### Requirement: Makefile targets
The Makefile SHALL provide the targets `up`, `down`, `migrate`, `test` and `lint`.

#### Scenario: Start and stop
- **WHEN** a developer runs `make up` and later `make down`
- **THEN** the local stack starts and then stops

### Requirement: Monitoring services are not started
Prometheus and Grafana SHALL appear in `docker-compose.yml` only as commented-out blocks, and no metrics code SHALL be added in this change.

#### Scenario: Stack without monitoring
- **WHEN** a developer runs `docker compose up`
- **THEN** only Postgres and the API are started
