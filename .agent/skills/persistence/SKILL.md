---
name: persistence
description: Change PostgreSQL repositories, GORM mappings, SQL migrations, transactions, or transactional outbox behavior. Use for persistence features and database fixes in this repository.
---

# PostgreSQL changes

Read the affected domain repository contract, adapter under `internal/repository/<resource>/postgresql`, and relevant SQL in `migrations/`. Shared CRUD lives in `internal/pkg/postgresql/repository.go`; adapters own models, conversions, filters, and update maps.

## Persistence invariants

- Scope user-owned reads/writes by `user_id`, including custom filters and relationship lookups. Domain repository contracts declare CRUD methods explicitly.
- Route participating queries through `internal/pkg/postgresql.DB(ctx, fallback)` to join context-carried transactions.
- Use `ddd.UnitOfWork.Within` for multiple related writes. Pass its callback context to all repository/outbox operations; do not retain it after the callback. Single independent writes can call repositories directly. Nested units use savepoints.
- Map database failures through `RepositoryError` at the persistence boundary. Inspect `internal/pkg/postgresql/error.go` before adding error cases. Shared error types/constructors live in `internal/pkg/err`; preserve HTTP statuses and messages when updating imports and callers.
- Keep DAO fields, domain conversions, and `Changes` maps aligned. Map updates persist zero values and NULLs; GORM struct updates can skip `false` and other zero values.
- Preserve domain-generated IDs and audit timestamps; inspect DAO GORM tags before adding automatic timestamp behavior.
- Preserve date-only planning values and time normalization. Quote reserved columns through GORM's quoting helper as existing filters do, and bind query values.

## Schema and relationships

Schema provisioning is external; application startup does not run migrations. Add paired, ordered `.up.sql`/`.down.sql` files following `migrations/` for schema changes. Do not substitute startup AutoMigrate.

Goal deletion relies on `ON DELETE SET NULL` in `migrations/000003_goal_delete_set_null.up.sql`. Preserve child goals/tasks and ownership constraints when changing relationships. `app/goal_delete_test.go` describes observable behavior.

For outbox changes, inspect `pkg/outbox`, `internal/pkg/postgresql/outbox`, and its tests. Business and outbox writes in one transaction must share the callback context.

Verify PostgreSQL behavior using `internal/testutil/postgresql.go` with a disposable `ATM_TEST_POSTGRES` URL. Cover rollback, retained links, ownership, or zero-value persistence when those behaviors change. Report skipped database checks explicitly.

## Source formatting

Follow the repository `.editorconfig`: UTF-8, LF, final newlines, and tabs for Go source. Use native `gofmt` formatting for changed Go files; leave Go module/workspace formatting to the Go toolchain.

## Go lint standard

Use `.golangci.yaml` as the shared lint configuration, with the golangci-lint version pinned in `.github/workflows/build.yml`. Run `make lint-config` to validate configuration, `make fmt` to apply gofmt/goimports/golines, `make fmt-check` to inspect formatting differences, and `make lint` to check all packages. Native gofmt and `.editorconfig` remain the formatting baseline; goimports groups this module's imports separately. Golines wraps long code at a 100-column target (tabs count as four columns). Write long struct literals over multiple lines, one field per line, with a trailing comma; keep nested literals multiline too. Do not use several field initializers on one line in an expanded literal. Run `make fmt` and `make fmt-check` to apply and verify the configured formatting. `.vscode/settings.json` uses the same formatter on save; EditorConfig supplies the 100-column guide. Golines wraps by width, so check the one-field-per-line rule manually for expanded and nested struct literals even when an inner literal fits under the width target.

The baseline uses golangci-lint's standard linters plus bodyclose, errorlint, nilerr, nolintlint, rowserrcheck, and sqlclosecheck. Keep errors compatible with wrapping, close HTTP response bodies and SQL resources, and check SQL iteration errors. Run lint before successful-build test cleanup so test files are checked too.

Fix findings in changed code without weakening the shared configuration to hide failures. Any necessary `//nolint:<linter>` must name the specific linter and explain why the warning is inapplicable. Report existing unrelated findings and tool/environment failures separately from newly introduced issues. Generic linters do not enforce DTO signatures, package placement, or domain-error propagation; check those skill conventions during implementation.
