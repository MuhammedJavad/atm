# Architecture

The root `main.go` calls `cmd.Run` in `cmd/main.go`, which owns startup, signal handling, and explicit constructor wiring; the optional command is `serve`. Configuration uses `config.Load()` with environment helpers and defaults, matching the insight-hub pattern. Startup validates required settings. SIGINT/SIGTERM cancel startup or initiate shutdown; shutdown uses a fresh bounded context to drain HTTP requests before closing PostgreSQL. If draining reaches its deadline, HTTP connections are closed. The command owns PostgreSQL and native HTTP server lifecycles explicitly. Startup has a 15-second timeout; database ping failures close the pool, HTTP startup failures close infrastructure, and shutdown drains HTTP with a fresh 15-second context before closing PostgreSQL. Unexpected HTTP serve failures also trigger cleanup. Structured logging uses `log/slog`.

`internal/delivery/http` registers account, goal, and task routes through `http.ServeMux`. The delivery/auth layer issues and verifies stateless HS256 JWTs with a fixed 24-hour lifetime. Middleware checks signatures, required claims, and account existence before placing the account ID in request context. User use cases handle credential verification, registration, lookup, and deletion. Middleware checks account existence through the same user lookup use case used by the current-user endpoint. Repository lookups use `GetInput` with either an ID or email. The `User` domain owns validation and password rules; DAO and response types own persistence and JSON mappings. Logout discards tokens client-side; there is no token store or revocation list. Observability assigns UUID request IDs, logs response timing and status, and records metrics. Security middleware limits request bodies and adds response headers.

`internal/usecases` contains goal and task operations, their own DTOs, and HTTP handlers. Domain models enforce field and relationship rules. Every private business handler accepts context plus one operation-specific input DTO from `dto.go`; list inputs embed their domain filter. Repository errors are mapped to shared application errors from `internal/pkg/err` at the persistence boundary and returned unchanged by use cases. Domain validation returns domain errors directly; use cases propagate them unchanged. HTTP response and JSON-body helpers live in `internal/pkg/httpx`; operation-specific ID and filter parsing stays in use-case HTTP adapters.

`internal/pkg/postgresql` provides shared persistence and context-carried transactions. Goal and task PostgreSQL adapters implement their domain repository contracts. Multiple related writes use UnitOfWork; single writes call the repository directly. The outbox follows the same transaction context and lives in `internal/pkg/postgresql/outbox`, with its contract in `pkg/outbox`.

Supabase is accessed through its PostgreSQL connection URL. The application expects the database schema to be provisioned externally. The PostgreSQL integration helper supports isolated schemas when `ATM_TEST_POSTGRES` is configured; CI supplies PostgreSQL. Test source files are removed after successful verification and builds under the project cleanup convention.

Dependency composition follows the existing module files:
`internal/pkg/module.go` creates shared infrastructure;
`internal/repository/module.go` creates repository interfaces;
`internal/usecases/module.go` calls each operation's module constructor;
`internal/delivery/http/start.go` creates the mux and calls the private constructor in `handler.go` to register routes. Module functions use ordinary calls and return values.
Adding a dependency requires updating a constructor call, so missing arguments
are checked at compile time.

Operation modules construct their use case directly and return its HTTP handler method; they have no separate constructor wrappers. `cmd/main.go` creates dependencies and calls delivery `Start(ctx, Params)`. The delivery package creates the mux in `start.go`; its private constructor and business route registration remain in `handler.go`. Health and readiness live in `helth.go`.
