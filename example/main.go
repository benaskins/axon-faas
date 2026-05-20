//go:build ignore

// Example: deploying an axon-built service to AWS Lambda behind a
// Function URL.
//
// Build with `GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bootstrap`
// and package as a zip for AWS Lambda. Configure the Function URL invoke
// mode to BUFFERED (the default).
package main

import (
	"net/http"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/benaskins/axon"
	faas "github.com/benaskins/axon-faas"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("hello from lambda"))
	})

	handler := axon.AppHandler(mux, axon.HandlerOptions{})
	lambda.Start(faas.Mount(handler))
}
