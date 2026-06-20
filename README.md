# golang-coolify

A production-ready Go backend starter kit: spec-first OpenAPI, pragmatic clean
architecture, Postgres via pgx, Docker multi-stage builds, and a Coolify-ready
deploy. Ships with one working vertical slice — a `tasks` resource — that proves
the whole loop: **OpenAPI spec → generated handlers → service → repository →
Postgres → tests → container**.

## Quick start

```bash
cp .env.example .env          # adjust if needed
make up                       # start Postgres + Redis
export DATABASE_URL=postgres://app:app@localhost:5432/app?sslmode=disable
make migrate-up               # apply migrations
make run                      # run the server (also runs `make up`)
```

Then:

```bash
curl -s localhost:8080/health
curl -s -X POST localhost:8080/tasks -d '{"title":"buy milk"}'
curl -s localhost:8080/tasks
```

Or run everything in containers:

```bash
docker compose up --build
```

## Working from the spec

`api/openapi.yaml` is the single source of truth. To change the API:

1. Edit `api/openapi.yaml`.
2. Run `make gen` — regenerates `internal/transport/http/gen/` (never hand-edit it).
3. Implement any new methods on the generated `gen.ServerInterface` in
   `internal/transport/http/server.go`.

CI fails if generated code drifts from the spec.

## Common commands

| Command            | What it does                                        |
| ------------------ | --------------------------------------------------- |
| `make gen`         | Regenerate HTTP layer from `api/openapi.yaml`       |
| `make fmt`         | `gofmt` + `goimports`                               |
| `make lint`        | `golangci-lint run`                                 |
| `make test`        | `go test -race -cover ./...`                        |
| `make build`       | Compile the server binary to `./tmp/server`         |
| `make up` / `down` | Start / stop Postgres + Redis                       |
| `make migrate-up`  | Apply migrations (needs `DATABASE_URL` exported)    |

## Architecture

Dependencies point **inward** only:

```
transport (http) → service → domain ← repository
```

- **`internal/domain`** — entities and the `TaskRepository` port. Imports nothing
  from the other layers.
- **`internal/service`** — use-cases / business rules. Depends only on `domain`.
- **`internal/repository/postgres`** — implements `domain.TaskRepository` with pgx.
- **`internal/transport/http`** — thin handlers implementing the generated
  `ServerInterface`: decode/validate → call service → encode JSON.
- **`internal/platform/database`** — pgxpool connector.
- **`cmd/server`** — wiring, graceful shutdown on `SIGTERM`, and a
  `server healthcheck` subcommand for distroless containers.

## Tests

- Unit tests are table-driven and use hand-written in-memory fakes (no mocking
  framework): `internal/service/task_service_test.go`.
- Integration tests use [testcontainers-go](https://golang.testcontainers.org/)
  to spin up an ephemeral Postgres, apply `migrations/`, and exercise the real
  repository: `internal/repository/postgres/task_repository_test.go`. They
  `t.Skip` automatically when Docker is unavailable.

## Deploying to Coolify

Claude Code can't drive the Coolify UI, so do these manually:

1. **New Resource → Application → from your Git repo.** Build pack: **Dockerfile**
   (builds the `prod` distroless target).
2. Set the **Health Check** path to `/health` (enables zero-downtime rolling deploys).
3. Add **environment variables**: `PORT=8080`, `DATABASE_URL`, `REDIS_URL` (use the
   internal hostnames from the Coolify DB resources).
4. **New Resource → Database → PostgreSQL** (and Redis). Copy their internal
   connection strings into the app's env vars. Enable **scheduled S3 backups** on
   Postgres (daily minimum).
5. Run migrations on deploy: add a release/predeploy step running
   `migrate -path migrations -database "$DATABASE_URL" up`, or run it once manually.
6. Enable **preview deployments** for pull requests.
7. Confirm the app's `EXPOSE`d port (8080) matches the port Coolify routes to.
