# axon-faas

AWS Lambda Function URL adapter for `axon.AppHandler`.

Import: `github.com/benaskins/axon-faas`

## What it does

Translates AWS Lambda Function URL invocations into `*http.Request` / `http.ResponseWriter` so the same handler composition that runs under `axon.ListenAndServe` on a long-running server runs on Lambda without service-code changes.

## Usage

```go
package main

import (
    "net/http"

    "github.com/aws/aws-lambda-go/lambda"
    "github.com/benaskins/axon"
    "github.com/benaskins/axon-faas"
)

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /api/hello", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("hello from lambda"))
    })

    handler := axon.AppHandler(mux, axon.HandlerOptions{})
    lambda.Start(faas.Mount(handler))
}
```

## Scope

v0.1.0 ships intentionally small:

- AWS Lambda Function URL invocation only (no API Gateway adapters yet)
- Buffered responses only (no SSE / streaming)
- One option: `WithStripBasePath(prefix)` to strip a path prefix before dispatch

Streaming, API Gateway HTTP API, and other invocation surfaces land when a real consumer drives them.

## Dependencies

`aws-lambda-go` only. No axon-* imports.
