@AGENTS.md

## Conventions

- Functional options pattern (`Option func(*config)`) for Mount configuration
- Translation functions are unexported helpers; Mount is the public surface
- Mirror `axon.AppHandler` defaults: `slog.Default()` for logs, noop for metrics
- Keep stdlib + `aws-lambda-go` only; no axon-* imports

## Constraints

- No streaming / SSE; reject `http.Flusher` calls silently (buffered semantics)
- No live AWS calls in tests; drive translation from synthetic event structs
- Do not depend on any axon-* module; this is a runtime adapter, not a domain package

## Testing

- `go test ./...` covers translation and Mount end-to-end
- `go vet ./...` for lint
- Coverage threshold: 70%
