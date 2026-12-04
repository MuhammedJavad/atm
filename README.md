# ATM

A Go HTTP API for goal and task CRUD. The server uses `net/http`, GORM, and explicit constructors for application wiring.

Run with Supabase PostgreSQL:

```sh
# Generate once and persist the same secret across restarts and replicas.
export JWT_SIGNING_KEY="$(openssl rand -hex 32)"
export DATABASE_URL='postgresql://postgres:password@host:5432/postgres?sslmode=require'
# See .env.example for optional environment variables.
go run . serve
```

For local PostgreSQL in Docker:

```sh
docker compose -f deploy/compose.dependencies.yml up -d --wait
# Generate once and persist across restarts.
export JWT_SIGNING_KEY="$(openssl rand -hex 32)"
DATABASE_URL='postgresql://atm:atm-local-change-me@127.0.0.1:5433/atm?sslmode=disable' go run . serve
```

The dependency container loads the table schemas on first initialization and persists data in a Docker volume. Set `ATM_DB_PASSWORD` to override its local default and use the same password in `DATABASE_URL`.

The default address is `127.0.0.1:5100`. Set `DATABASE_URL` to your Supabase PostgreSQL connection URL. Configuration comes from environment variables through `config.Load()`, with defaults for optional values. Invalid integer syntax falls back to the default, following the insight-hub pattern; invalid port ranges and database settings are rejected at startup. PostgreSQL expects the database schema to be provisioned externally. The `migrations/` directory contains current table schemas, one file per table, with no versioned up/down migrations. Provision a fresh database in this order: `users.sql`, `goals.sql`, `tasks.sql`, `outbox.sql`. The goals schema also defines the shared audit function. The root `main.go` calls `cmd.Run`; `cmd/main.go` owns application wiring and graceful lifecycle management. Run with no arguments or `serve`; logs use `log/slog`.

Fresh Docker databases load the table schemas automatically. These are schema definitions for new databases; do not replay them over an existing database. Existing account data is preserved. Register and log in to obtain a stateless 24-hour JWT bearer token for goal and task requests. Existing records keep their original owner IDs as login-disabled accounts. See [account endpoints](docs/API.md#accounts).

Business routes under `/api/v1`:

- `POST /goals`, `GET /goals`, `GET /goals/{id}`, `PUT /goals/{id}`, `DELETE /goals/{id}`
- `POST /tasks`, `GET /tasks`, `GET /tasks/{id}`, `PUT /tasks/{id}`, `DELETE /tasks/{id}`

Task completion is an editable `completed` field. There are no calendar, history, scheduling, or separate completion operations. Health and readiness checks remain at `/health/live` and `/health/ready` (aliases `/health` and `/ready`), with service/database metrics at `/metrics`.

Operations live in `internal/usecases/<resource>/<operation>`. Each use case owns its output DTO. Route registration uses named `http.HandlerFunc` values. Repository contracts declare their CRUD methods explicitly; SQL implementations share persistence through `internal/pkg/database`. HTTP response helpers live in `internal/pkg/httpx`.

Goals retain year/month planning periods and optional parent links. Tasks retain optional goal links, dates, and optional times. Dates use `YYYY-MM-DD`, times use `HH:mm` or `HH:mm:ss`, and audit timestamps use UTC. Task week starts are calculated from the task date if omitted. Deleting a goal transactionally unlinks child goals and tasks, preserving them.

```sh
go test ./...
go test -race ./...
go build ./...
```

Test source files are removed after successful verification and builds under the project convention; `go test` has no behavioral coverage when those files are absent. When test sources are present, set `ATM_TEST_POSTGRES` to a disposable PostgreSQL database URL to run HTTP CRUD, lifecycle, and outbox integration tests. Each test creates and removes its own schema. Without this variable, database integration tests are skipped; unit and wiring tests still run.

See [API examples](ATM.http) and [API details](docs/API.md).

Dependency wiring starts in `cmd/main.go`: infrastructure is created first,
then repositories, use cases, and HTTP routes. Each use-case `module.go` is an ordinary Go function that returns its handler. The HTTP delivery package owns mux creation and route registration through `Start(ctx, Params)`.
For example, `goallist.Module(goallist.Params{Goals: repositories.Goals})`
constructs a goal-list handler with its repository, using the same constructor
injection idea as passing dependencies with `new` in .NET. All dependencies are
visible at the call site and checked by the Go compiler.

### SQLite

For a local database without PostgreSQL or CGO:

```sh
DB_DRIVER=sqlite DATABASE_URL=./atm.db JWT_SIGNING_KEY='local-development-key-at-least-32-bytes' go run . serve
```

PostgreSQL remains the default driver. SQLite creates its schema on startup and
reuses the existing repositories and transactional outbox. Foreign keys are
enabled on every connection; writes use a single connection with a five-second
busy timeout. SQLite supports filename and file URI connection strings.
The pure-Go driver is [glebarez/sqlite](https://github.com/glebarez/sqlite).
