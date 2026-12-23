DATABASE_URL ?= postgres://user:1234@localhost:5432/searchive?sslmode=disable
DATABASE_SCHEMA ?= searchive
ADMIN_USER ?= Admin
ADMIN_PASS ?= 12341234
GO ?= go
DOCKER_COMPOSE ?= docker compose

ifeq (add-admin,$(firstword $(MAKECMDGOALS)))
  ADD_ADMIN_ARGS := $(wordlist 2,$(words $(MAKECMDGOALS)),$(MAKECMDGOALS))
  ifneq ($(ADD_ADMIN_ARGS),)
    $(eval $(ADD_ADMIN_ARGS):;@:)
  endif
endif

.PHONY: db-up db-down migrate-up migrate-down migrate-status clean-db add-admin sqlc proto test test-backend test-worker build-backend build-frontend build-processor dev-infra dev-backend dev-worker dev-frontend lint

db-up:
	$(DOCKER_COMPOSE) up -d

dev-infra: db-up
	curl -fsS -X PUT http://127.0.0.1:9000/searchive >/dev/null || true
	$(MAKE) migrate-up

build-backend:
	mkdir -p backend/bin
	cd backend && $(GO) build -trimpath -ldflags="-s -w" -o bin/searchive-server ./cmd/server

build-frontend:
	cd frontend && npm run build

build-processor:
	cmake -S worker/processor -B worker/build -DCMAKE_BUILD_TYPE=Release -DSEARCHIVE_BUILD_TESTS=OFF
	cmake --build worker/build -j

dev-backend:
	cd backend && $(GO) run ./cmd/server serve

dev-worker:
	cd worker && $(GO) run ./cmd/worker

dev-frontend:
	cd frontend && npm run dev

db-down:
	$(DOCKER_COMPOSE) down

migrate-up:
	cd backend && DATABASE_URL="$(DATABASE_URL)" DATABASE_SCHEMA="$(DATABASE_SCHEMA)" $(GO) run ./cmd/server migrate up

migrate-down:
	cd backend && DATABASE_URL="$(DATABASE_URL)" DATABASE_SCHEMA="$(DATABASE_SCHEMA)" $(GO) run ./cmd/server migrate down

migrate-status:
	cd backend && DATABASE_URL="$(DATABASE_URL)" DATABASE_SCHEMA="$(DATABASE_SCHEMA)" $(GO) run ./cmd/server migrate status

clean-db:
	cd backend && DATABASE_URL="$(DATABASE_URL)" DATABASE_SCHEMA="$(DATABASE_SCHEMA)" $(GO) run ./cmd/server clean-db

add-admin:
	$(eval _ADMIN_USER := $(if $(word 1,$(ADD_ADMIN_ARGS)),$(word 1,$(ADD_ADMIN_ARGS)),$(ADMIN_USER)))
	$(eval _ADMIN_PASS := $(if $(word 2,$(ADD_ADMIN_ARGS)),$(word 2,$(ADD_ADMIN_ARGS)),$(ADMIN_PASS)))
	cd backend && DATABASE_URL="$(DATABASE_URL)" DATABASE_SCHEMA="$(DATABASE_SCHEMA)" $(GO) run ./cmd/server add-admin "$(_ADMIN_USER)" "$(_ADMIN_PASS)"

sqlc:
	sqlc generate
	sqlc compile
	sqlc vet

proto:
	protoc -I proto --go_out=gen/go --go_opt=paths=source_relative --go-grpc_out=gen/go --go-grpc_opt=paths=source_relative proto/worker/v1/worker.proto

test: test-backend test-worker

test-backend:
	cd backend && $(GO) test -race ./...

test-worker:
	if [ -f worker/go.mod ]; then cd worker && $(GO) test -race ./...; fi
	if [ -f worker/build/CTestTestfile.cmake ]; then ctest --test-dir worker/build --output-on-failure; fi

lint:
	cd backend && $(GO) vet ./...
	if command -v golangci-lint >/dev/null 2>&1; then cd backend && golangci-lint run ./...; fi
	if [ -f worker/go.mod ]; then cd worker && $(GO) vet ./...; fi
	sqlc compile
	sqlc vet
