CURR_DIR := $(dir $(abspath $(lastword $(MAKEFILE_LIST))))
-include ${CURR_DIR}/config.env

# MIGRATION
.PHONY: migrate-up migrate-down migrate-status
migrate-up:
	docker run --rm -v ./internal/db/migrations:/migrations -v ./config.env:/goose-docker/.env --network host \
  -e GOOSE_DRIVER="postgres" \
  -e GOOSE_DBSTRING=$(POSTGRES_CONN_STR) \
	-e GOOSE_COMMAND=up \
  ghcr.io/kukymbr/goose-docker:3.24.2

migrate-down:
	docker run --rm -v ./internal/db/migrations:/migrations -v ./config.env:/goose-docker/.env --network host \
  -e GOOSE_DRIVER="postgres" \
  -e GOOSE_DBSTRING=$(POSTGRES_CONN_STR) \
	-e GOOSE_COMMAND=down \
  ghcr.io/kukymbr/goose-docker:3.24.2

migrate-status:
	docker run --rm -v ./internal/db/migrations:/migrations -v ./config.env:/goose-docker/.env --network host \
  -e GOOSE_DRIVER="postgres" \
  -e GOOSE_DBSTRING=$(POSTGRES_CONN_STR) \
	-e GOOSE_COMMAND=status \
  ghcr.io/kukymbr/goose-docker:3.24.2
# END MIGRATION

# COMPOSE
.PHONY: compose-up compose-down compose-build
compose-up:
	cp config.env .env
	docker compose up -d

compose-down:
	docker compose down

compose-build:
	docker compose build
# END COMPOSE

# GENERATION
.PHONY: gen-mocks
gen-mocks:
	docker run --rm -v "${CURR_DIR}":/src -w /src vektra/mockery:v3.7.0
# END GENERATION