---
name: api
description: Implement or change goal/task HTTP endpoints, DTOs, domain behavior, and explicit use-case wiring. Use for API features and fixes in this repository.
---

# API changes

Work from the repository root. Read `docs/API.md` and the nearest operation under `internal/usecases/<goal|task>/<operation>` before editing. These describe existing behavior. The conventions below are the target for new or refactored code; existing examples may not yet comply.

## Follow the vertical slice

- `dto.go` owns operation-specific input/output; `http.go` handles HTTP; `handler.go` orchestrates domain/repository calls; `module.go` constructs the handler with explicit dependencies. Use `internal/usecases/task/add` as a write example and corresponding get/list operations for reads.
- Keep business validation in `internal/domain`, with orchestration and relationship lookups in use cases. Repository contracts live in `internal/domain/<resource>/repository.go`; persistence models stay in adapters.
- Obtain identity through `httpx.User(req)` and assign it to an input field tagged `json:"-"`. The current auth stub supplies a fixed identity; client headers and bodies must not override it.
- Keep all use-case business handlers private (`handle`). Accept `context.Context` plus exactly one operation-specific `input` DTO declared in `dto.go`, rather than separate user/filter/field arguments. Input DTOs may embed another object, such as a domain filter. Keep the HTTP adapter private (`handler`) and export only the `Module` function from each operation package. Construct the `useCase` directly in `Module` and return its bound `handler` method. Do not add wrapper constructors such as `newUseCase` or `newHandler`; business handlers and HTTP adapters stay private. `Params` remains an exported dependency-data type for module callers; it does not expose a second construction entry point.
- Reuse `internal/pkg/httpx` parsing, envelopes, and error mapping. Shared error types and constructors live in `internal/pkg/err` (package `err`): `Error`, `Invalid`, `NotFound`, `Conflict`, `DomainError`, and `InternalError`. When refactoring, migrate callers and HTTP error matching together while preserving statuses/messages. Domain constructors, methods, and value-object validation return domain errors created with `err.DomainError` from inside the domain layer. Use cases return those errors unchanged, just as they return already-mapped repository errors; do not wrap domain errors in use cases.
- New operations need a `Module(Params) http.HandlerFunc` constructor in their existing `module.go`, a field and constructor call in `internal/usecases/module.go`, and a matching route in `internal/delivery/http/handler.go`. Pass dependencies through plain Go structs and constructor arguments. Use its registration helper to retain middleware.

## Preserve affected contracts

- PUT replaces editable fields. Nullable links/notes and `completed:false` must survive decoding and persistence.
- IDs are positive uint64 JSON numbers. Preserve their representation unless the requested contract changes it.
- Planning dates use `YYYY-MM-DD`; the shared body reader normalizes `in`, `on`, and `weekStart`. Audit timestamps use UTC. Task times accept `HH:mm` or `HH:mm:ss` and normalize to seconds.
- Tasks derive Monday week starts; explicit week starts must match. Start/end occur as a pair with end after start; overlaps are allowed. Inspect the goal domain/use cases for parent period and relationship validation.
- Goal deletion unlinks and preserves child goals/tasks. Inspect its migration and tests before modifying it.
- Existing success statuses include 200 for create/update/task-delete and 202 for goal-delete. Read `docs/API.md` for error statuses and envelope details.

Update `docs/API.md` and relevant `ATM.http` examples when the public contract changes. Verify affected behavior and constructor wiring using `docs/VERIFICATION.md`. Add calendar, scheduling, or separate completion operations only when requested.

## Source formatting

Follow the repository `.editorconfig`: UTF-8, LF, final newlines, and tabs for Go source. Use native `gofmt` formatting for changed Go files; leave Go module/workspace formatting to the Go toolchain.

## Go lint standard

Use `.golangci.yaml` as the shared lint configuration, with the golangci-lint version pinned in `.github/workflows/build.yml`. Run `make lint-config` to validate configuration, `make fmt` to apply gofmt/goimports/golines, `make fmt-check` to inspect formatting differences, and `make lint` to check all packages. Native gofmt and `.editorconfig` remain the formatting baseline; goimports groups this module's imports separately. Golines wraps long code at a 100-column target (tabs count as four columns). Write long struct literals over multiple lines, one field per line, with a trailing comma; keep nested literals multiline too. Do not use several field initializers on one line in an expanded literal. Run `make fmt` and `make fmt-check` to apply and verify the configured formatting. `.vscode/settings.json` uses the same formatter on save; EditorConfig supplies the 100-column guide. Golines wraps by width, so check the one-field-per-line rule manually for expanded and nested struct literals even when an inner literal fits under the width target.

The baseline uses golangci-lint's standard linters plus bodyclose, errorlint, nilerr, nolintlint, rowserrcheck, and sqlclosecheck. Keep errors compatible with wrapping, close HTTP response bodies and SQL resources, and check SQL iteration errors. Run lint before successful-build test cleanup so test files are checked too.

Fix findings in changed code without weakening the shared configuration to hide failures. Any necessary `//nolint:<linter>` must name the specific linter and explain why the warning is inapplicable. Report existing unrelated findings and tool/environment failures separately from newly introduced issues. Generic linters do not enforce DTO signatures, package placement, or domain-error propagation; check those skill conventions during implementation.

## Delivery and startup ownership

The delivery entry point is `Start(ctx, Params)` in `internal/delivery/http/start.go`. Create `http.ServeMux` there; command code must not construct or register HTTP routes. Keep the private `new(Params)` constructor and business route registration in `handler.go`, alongside the `Server` lifecycle methods. Put health/readiness routes in `helth.go`. Do not restore redundant delivery `module.go` or `internal.go` wrappers. The command creates dependencies and calls `Start` with configuration, database, handlers, metrics, and logger. Preserve bounded startup, a fresh bounded shutdown context, and HTTP draining before database closure.
