# Contributing

## Scope

Contributions should provide reusable Chrome DevTools Protocol capabilities. Site-specific URLs, selectors, credentials, scraping schemas and retry policy belong in consumer applications.

## Development

```bash
go test ./...
go test -race ./...
go vet ./...
gofmt -w .
```

Add focused tests for behavior changes. Public API changes must update `docs/technical/` and `CHANGELOG.md`.

## Compatibility

Keep existing APIs source-compatible within a major version. Breaking changes after `v1.0.0` require a new Go module major path.
