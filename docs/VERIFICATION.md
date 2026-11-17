# Verification

Project convention removes `*_test.go` files after successful tests, lint, and builds.
The commands below execute tests only when test sources are present. A subsequent
run reporting `[no test files]` does not repeat the earlier behavioral checks.

Run `go test ./...`, `go test -race ./...`, and `go build ./...`.

Set `ATM_TEST_POSTGRES` to a disposable PostgreSQL database URL for integration tests. Tests create isolated schemas, exercise HTTP CRUD and transactional outbox behavior, and remove their schemas afterward. The database user must be able to create schemas. Without this variable, integration tests are skipped.

When present, `TestExplicitApplicationWiring` validates constructor wiring without a live database. Configuration tests verify environment overrides, integer defaults, and startup validation. Lifecycle tests cover startup cancellation, rollback, bounded shutdown, request draining, and forced connection closure after the deadline. In environments that prohibit TCP binding, in-memory HTTP connections can verify draining and connection closure. CI supplies PostgreSQL for integration tests.

## Formatting and lint

Use golangci-lint at the version pinned in `.github/workflows/build.yml`.
`.golangci.yaml` defines the project baseline: standard linters, targeted error
and resource checks, and gofmt/goimports/golines formatting. Golines targets 100 columns; long struct literals should put each field on its own line, including nested literals. The Go language version
is inferred from `go.mod`.

```sh
make lint-config  # Validate the lint configuration.
make fmt-check    # Display formatting differences without changing files.
make fmt          # Apply gofmt and goimports.
make lint         # Validate configuration and lint all packages.
```

Follow `.editorconfig` for file encoding, line endings, indentation, and final
newlines. Use specific, explained `//nolint:<linter>` directives only when a
finding is inapplicable. Do not suppress findings by weakening the baseline.
The CI lint action uses the same configuration and checks formatting too.

Workspace Go editor settings in `.vscode/settings.json` invoke `golangci-lint fmt --stdin` on save, using the same configuration as `make fmt`. Editor diagnostics run fast linters; `make lint` and CI run the full configured set. Golines wraps by width; check nested struct literals manually for one-field-per-line layout. In each operation package, `Module` is the only exported function; it creates the use case directly and returns its private handler method, without constructor wrappers.
