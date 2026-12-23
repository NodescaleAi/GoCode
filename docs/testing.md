# Testing Strategy

Use unit tests for document/workspace behavior, table-driven parser and path tests, temporary-directory integration tests, UI smoke tests and cross-platform build checks. Run `go test ./...` and `go vet ./...` when dependencies and platform libraries are available.
