// Package faas adapts axon.AppHandler to AWS Lambda Function URL invocations
// so the same http.Handler composition can run on Lambda without service-code
// changes.
//
// Class: primitive
// UseWhen: Deploying an axon-built service to AWS Lambda behind a Function URL.
package faas
