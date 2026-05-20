package faas

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/aws/aws-lambda-go/events"
)

// Option configures Mount.
type Option func(*config)

type config struct {
	stripBasePath string
}

// WithStripBasePath removes the given prefix from the request path before
// dispatching to the handler. Useful when the Function URL sits behind a
// path-routed proxy or stage prefix.
func WithStripBasePath(prefix string) Option {
	return func(c *config) {
		c.stripBasePath = prefix
	}
}

// Mount adapts an http.Handler to a Lambda Function URL handler. The returned
// function can be passed directly to lambda.Start.
func Mount(handler http.Handler, opts ...Option) func(context.Context, events.LambdaFunctionURLRequest) (events.LambdaFunctionURLResponse, error) {
	cfg := &config{}
	for _, opt := range opts {
		opt(cfg)
	}
	return func(ctx context.Context, ev events.LambdaFunctionURLRequest) (events.LambdaFunctionURLResponse, error) {
		req, err := eventToRequest(ctx, ev)
		if err != nil {
			return events.LambdaFunctionURLResponse{StatusCode: http.StatusBadRequest, Body: err.Error()}, nil
		}
		if cfg.stripBasePath != "" && strings.HasPrefix(req.URL.Path, cfg.stripBasePath) {
			req.URL.Path = strings.TrimPrefix(req.URL.Path, cfg.stripBasePath)
			if req.URL.Path == "" {
				req.URL.Path = "/"
			}
		}
		rw := newResponseWriter()
		handler.ServeHTTP(rw, req)
		return captureToResponse(rw), nil
	}
}

// eventToRequest translates a Lambda Function URL invocation event into an
// *http.Request suitable for dispatch to a standard http.Handler.
func eventToRequest(ctx context.Context, ev events.LambdaFunctionURLRequest) (*http.Request, error) {
	var body io.Reader
	contentLength := int64(0)
	if ev.Body != "" {
		raw := []byte(ev.Body)
		if ev.IsBase64Encoded {
			decoded, err := base64.StdEncoding.DecodeString(ev.Body)
			if err != nil {
				return nil, fmt.Errorf("decode base64 body: %w", err)
			}
			raw = decoded
		}
		body = bytes.NewReader(raw)
		contentLength = int64(len(raw))
	}

	url := ev.RawPath
	if ev.RawQueryString != "" {
		url += "?" + ev.RawQueryString
	}

	req, err := http.NewRequestWithContext(ctx, ev.RequestContext.HTTP.Method, url, body)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.ContentLength = contentLength

	host := ev.Headers["host"]
	if host == "" {
		host = ev.RequestContext.DomainName
	}
	req.Host = host

	for name, value := range ev.Headers {
		req.Header.Set(name, value)
	}

	for _, c := range ev.Cookies {
		req.Header.Add("Cookie", c)
	}

	if ip := ev.RequestContext.HTTP.SourceIP; ip != "" {
		req.RemoteAddr = ip + ":0"
	}

	return req, nil
}

// responseWriter is a buffered http.ResponseWriter implementation that
// captures status, headers, and body for translation into a Lambda response.
type responseWriter struct {
	status      int
	header      http.Header
	body        bytes.Buffer
	wroteHeader bool
}

func newResponseWriter() *responseWriter {
	return &responseWriter{
		status: http.StatusOK,
		header: make(http.Header),
	}
}

func (w *responseWriter) Header() http.Header {
	return w.header
}

func (w *responseWriter) WriteHeader(code int) {
	if w.wroteHeader {
		return
	}
	w.status = code
	w.wroteHeader = true
}

func (w *responseWriter) Write(p []byte) (int, error) {
	w.wroteHeader = true
	return w.body.Write(p)
}

// captureToResponse converts a buffered responseWriter into a Lambda Function
// URL response. Binary bodies (non-text content types) are base64-encoded;
// Set-Cookie headers are moved to the Cookies slice.
func captureToResponse(rw *responseWriter) events.LambdaFunctionURLResponse {
	resp := events.LambdaFunctionURLResponse{
		StatusCode: rw.status,
		Headers:    make(map[string]string, len(rw.header)),
	}

	for name, values := range rw.header {
		if http.CanonicalHeaderKey(name) == "Set-Cookie" {
			resp.Cookies = append(resp.Cookies, values...)
			continue
		}
		if len(values) > 0 {
			resp.Headers[name] = values[len(values)-1]
		}
	}

	body := rw.body.Bytes()
	if isBinary(resp.Headers["Content-Type"]) {
		resp.Body = base64.StdEncoding.EncodeToString(body)
		resp.IsBase64Encoded = true
	} else {
		resp.Body = string(body)
	}
	return resp
}

func isBinary(contentType string) bool {
	if contentType == "" {
		return false
	}
	ct := strings.ToLower(contentType)
	if strings.HasPrefix(ct, "text/") {
		return false
	}
	if strings.Contains(ct, "json") || strings.Contains(ct, "xml") || strings.Contains(ct, "javascript") || strings.Contains(ct, "yaml") {
		return false
	}
	return true
}
