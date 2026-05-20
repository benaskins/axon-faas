# axon-faas

AWS Lambda Function URL adapter for `axon.AppHandler`.

## Build & Test

```bash
go test ./...
go vet ./...
```

## Architecture

- `faas.go` — `Mount(handler, opts...)` returns a Lambda Function URL handler. Internally translates `events.LambdaFunctionURLRequest` to `*http.Request`, captures the response, and emits an `events.LambdaFunctionURLResponse`.
- `faas_test.go` — translation unit tests + end-to-end Mount tests.
- `example/main.go` — toy service wiring `axon.AppHandler` with `faas.Mount`. Build-ignored.

## Public API

- `Mount(handler http.Handler, opts ...Option) func(context.Context, events.LambdaFunctionURLRequest) (events.LambdaFunctionURLResponse, error)`
- `WithStripBasePath(prefix string) Option`

## Constraints

- Buffered responses only. SSE / streaming is out of scope for v0.1.0.
- Function URL invocation only. No API Gateway adapters.
- Dependencies limited to `aws-lambda-go`; no axon-* imports.

## Testing

- Unit tests cover request translation, response capture, and Mount end-to-end.
- No live AWS calls; SAM CLI integration deferred.
