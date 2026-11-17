.PHONY: build run test race lint lint-config fmt fmt-check
build:
	CGO_ENABLED=0 go build -trimpath -o bin/atm .
run:
	go run . serve
test:
	go test ./...
race:
	go test -race ./...
lint: lint-config
	golangci-lint run ./...
lint-config:
	golangci-lint config verify
fmt:
	golangci-lint fmt
fmt-check:
	golangci-lint fmt --diff
