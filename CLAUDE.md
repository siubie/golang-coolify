# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A spec-first Go backend starter kit (clean architecture, Postgres, Docker,
Coolify-ready). The `tasks` resource is the reference vertical slice — copy its
shape (domain entity + port -> service -> postgres repo -> thin http handler ->
unit + integration tests) when adding new resources.

## Commands

    make gen          # regenerate HTTP layer from api/openapi.yaml (run after editing the spec)
    make fmt          # gofmt + goimports
    make lint         # golangci-lint run
    make test         # go test -race -cover ./...
    make build        # compile ./tmp/server
    make up / down    # start / stop Postgres + Redis
    make migrate-up   # apply migrations (needs DATABASE_URL exported)
    go test -race ./internal/service/...                                      # one package
    go test -race -run TestTaskRepository ./internal/repository/postgres/...  # one test

`golangci-lint` here is **v2** — `.golangci.yml` uses the v2 schema
(`version: "2"`, `linters.default`, `formatters`). Don't downgrade it to v1 syntax.

## Hard rules (do not deviate)

- **Spec is the source of truth.** Change `api/openapi.yaml` first, then `make gen`.
  Never hand-edit `internal/transport/http/gen/`. CI fails on drift between the spec
  and generated code.
- **Dependency rule.** `domain` imports nothing from `service`/`repository`/`transport`.
  Ports (interfaces) are defined in `domain`; implementations live outward
  (`repository/postgres`).
- **Keep handlers thin.** Transport decodes/validates and calls a service, then
  encodes JSON. Business rules live in `service`. All DB access is behind a `domain`
  repository interface.
- **Error mapping across layers.** Repositories translate infra errors into domain
  sentinels (e.g. `pgx.ErrNoRows -> domain.ErrNotFound`). Services add their own
  (`service.ErrEmptyTitle`). Transport maps those to status codes
  (`ErrEmptyTitle -> 400`, `domain.ErrNotFound -> 404`). Don't leak pgx errors past
  the repository.

## Conventions

- **Go idioms.** *Accept interfaces, return structs.* Don't add a layer or interface
  until something needs it. No mocking frameworks — write small in-memory fakes;
  use `testcontainers-go` for DB integration tests.
- **Tests.** Table-driven; `go test -race` must pass. New endpoints need a service
  unit test, and an integration test if they touch the DB. Integration tests must
  `t.Skip` when Docker is unavailable so plain `go test` never blocks.
- **Ops contract.** Every deployable keeps `GET /health` working and shuts down
  gracefully on `SIGTERM`. The `prod` image is distroless (no shell) — use the
  `server healthcheck` subcommand for container-level checks.
- **Small changes.** One vertical slice per PR; keep diffs reviewable (~200-400 lines).

## Adding a resource (the loop)

1. Add the path + schemas to `api/openapi.yaml`; `make gen`.
2. Add the entity + repository port to `internal/domain/`.
3. Implement the use-cases in `internal/service/` (+ table-driven unit test with a fake).
4. Implement the port in `internal/repository/postgres/` (+ testcontainers integration test).
5. Add a migration pair in `migrations/`.
6. Implement the generated `ServerInterface` methods in `internal/transport/http/server.go`.
7. Wire dependencies in `cmd/server/main.go`.
8. `make fmt && make lint && make test`.

## Keeping versions in sync

The `golang:1.25` tag in the `Dockerfile` must track the `go` directive in `go.mod`
(bump both together).
