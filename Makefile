# Local dev commands. Run `make check` before opening a PR.

# Local credentials only (same as docker-compose.yml).
DATABASE_URL ?= postgres://gateway:gateway@postgres:5432/gateway?sslmode=disable
# Compose puts the services in a network named <folder>_default.
NETWORK ?= $(notdir $(CURDIR))_default

.PHONY: up down migrate test lint check

up:
	docker compose up -d

down:
	docker compose down

# Runs the migrate/migrate image on the compose network.
migrate:
	docker run --rm --network $(NETWORK) \
		-v $(CURDIR)/migrations:/migrations \
		migrate/migrate -path=/migrations -database "$(DATABASE_URL)" up

test:
	go test -race ./...

# Fails if any file is not formatted.
lint:
	go vet ./...
	test -z "$$(gofmt -l .)"

check:
	go build ./...
	$(MAKE) lint
	$(MAKE) test
