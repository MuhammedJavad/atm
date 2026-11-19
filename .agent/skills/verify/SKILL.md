---
name: verify
description: Verify Go changes and diagnose HTTP, constructor wiring, lifecycle, configuration, or PostgreSQL test failures. Use when selecting regression coverage or investigating test failures in this repository.
---

# Verify Go changes

Read `docs/VERIFICATION.md`, `Makefile`, and `.github/workflows/build.yml` for checks. Use the Go version from `go.mod`; do not change it merely to accommodate a local toolchain.

## Select meaningful coverage

The test paths below are discovery hints for the current tree; tests may be absent after successful-build cleanup. Locate available tests before invoking them.

- HTTP parsing/envelopes: `internal/pkg/httpx` and `internal/delivery/http/read_test.go`.
- Operation HTTP behavior: nearby tests in `internal/usecases`.
- Dependency registration: locate `TestExplicitApplicationWiring`, which needs no live database.
- Module composition and identity: `internal/usecases/module_test.go` and `internal/delivery/http/read_test.go`.
- Goal deletion semantics: operation HTTP tests and disposable PostgreSQL integration coverage when present.
- Startup/shutdown and wiring: `cmd/main_test.go`; HTTP request draining and shutdown deadlines: `internal/delivery/http/handler_test.go`. The root `main.go` calls `cmd.Run` in `cmd/main.go`, which owns signal handling and lifecycle orchestration through `createDependencies` and a call to delivery `Start(ctx, Params)`. The delivery package owns the mux and listener in `start.go`, route registration and shutdown in `handler.go`, and health/readiness in `helth.go`. Configuration uses environment-only `config.Load()`; there is no separate app package.
- Outbox/transactions: `internal/pkg/postgresql/outbox/outbox_test.go`.
- Configuration environment overrides/defaults and startup validation: `config/config_test.go`. Configuration follows the insight-hub `Load()`/environment-helper pattern; malformed integers fall back to defaults, while invalid port ranges and database settings fail validation.

Start with affected packages or a focused `go test ./path -run TestName`, then complete checks appropriate to the change. Full documented verification:

```sh
go test ./...
go test -race ./...
go build ./...
```

CI also builds with `CGO_ENABLED=0` and runs golangci-lint. The Makefile exposes `make lint` and `make fmt`. Run formatting and lint checks for Go changes before the final build; report unavailable tools explicitly. Documentation-only changes do not need the Go suite.

## PostgreSQL tests

`ATM_TEST_POSTGRES` must point to a disposable PostgreSQL database whose user can create schemas. Reuse `internal/testutil.PostgreSQL`, which creates an isolated schema, sets its search path, and registers cleanup. CI supplies PostgreSQL.

Without the variable, database tests skip. A passing default suite does not establish database correctness; report whether integration tests actually ran. Do not substitute production credentials or print connection strings while diagnosing failures.

Add regression coverage for changed observable behavior rather than restating implementation. Report passed, failed, and skipped checks, including environment limits that leave behavior unverified.

## Source formatting

Follow the repository `.editorconfig`: UTF-8, LF, final newlines, and tabs for Go source. Use native `gofmt` formatting for changed Go files; leave Go module/workspace formatting to the Go toolchain.

## Successful-build cleanup

After verification and a successful `go build ./...`, remove project test files (`*_test.go`) as requested by this project's convention. Run tests before removing them and do not remove tests while the build is failing. Limit cleanup to this repository's source files, excluding dependency/vendor trees. Build again after cleanup to catch production code that incorrectly depends on test-only declarations. Report removed tests and distinguish pre-cleanup test results from the final build result. Do not remove tests merely when editing these skill instructions.

## Go lint standard

Use `.golangci.yaml` as the shared lint configuration, with the golangci-lint version pinned in `.github/workflows/build.yml`. Run `make lint-config` to validate configuration, `make fmt` to apply gofmt/goimports/golines, `make fmt-check` to inspect formatting differences, and `make lint` to check all packages. Native gofmt and `.editorconfig` remain the formatting baseline; goimports groups this module's imports separately. Golines wraps long code at a 100-column target (tabs count as four columns). Write long struct literals over multiple lines, one field per line, with a trailing comma; keep nested literals multiline too. Do not use several field initializers on one line in an expanded literal. Run `make fmt` and `make fmt-check` to apply and verify the configured formatting. `.vscode/settings.json` uses the same formatter on save; EditorConfig supplies the 100-column guide. Golines wraps by width, so check the one-field-per-line rule manually for expanded and nested struct literals even when an inner literal fits under the width target.

The baseline uses golangci-lint's standard linters plus bodyclose, errorlint, nilerr, nolintlint, rowserrcheck, and sqlclosecheck. Keep errors compatible with wrapping, close HTTP response bodies and SQL resources, and check SQL iteration errors. Run lint before successful-build test cleanup so test files are checked too.

Fix findings in changed code without weakening the shared configuration to hide failures. Any necessary `//nolint:<linter>` must name the specific linter and explain why the warning is inapplicable. Report existing unrelated findings and tool/environment failures separately from newly introduced issues. Generic linters do not enforce DTO signatures, package placement, or domain-error propagation; check those skill conventions during implementation.
