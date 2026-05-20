package faas

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

func TestEventToRequest_BasicGET(t *testing.T) {
	ev := events.LambdaFunctionURLRequest{
		Version:        "2.0",
		RawPath:        "/api/hello",
		RawQueryString: "",
		Headers:        map[string]string{"host": "abc123.lambda-url.ap-southeast-2.on.aws"},
		RequestContext: events.LambdaFunctionURLRequestContext{
			DomainName: "abc123.lambda-url.ap-southeast-2.on.aws",
			HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{
				Method: "GET",
				Path:   "/api/hello",
			},
		},
	}

	req, err := eventToRequest(context.Background(), ev)
	if err != nil {
		t.Fatalf("eventToRequest: %v", err)
	}
	if req.Method != "GET" {
		t.Errorf("Method = %q, want GET", req.Method)
	}
	if req.URL.Path != "/api/hello" {
		t.Errorf("Path = %q, want /api/hello", req.URL.Path)
	}
	if req.URL.RawQuery != "" {
		t.Errorf("RawQuery = %q, want empty", req.URL.RawQuery)
	}
	if req.Host != "abc123.lambda-url.ap-southeast-2.on.aws" {
		t.Errorf("Host = %q", req.Host)
	}
}

func TestEventToRequest_QueryString(t *testing.T) {
	ev := events.LambdaFunctionURLRequest{
		RawPath:        "/search",
		RawQueryString: "q=hello&limit=10",
		RequestContext: events.LambdaFunctionURLRequestContext{
			HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{Method: "GET", Path: "/search"},
		},
	}

	req, err := eventToRequest(context.Background(), ev)
	if err != nil {
		t.Fatalf("eventToRequest: %v", err)
	}
	if req.URL.RawQuery != "q=hello&limit=10" {
		t.Errorf("RawQuery = %q", req.URL.RawQuery)
	}
	if got := req.URL.Query().Get("q"); got != "hello" {
		t.Errorf("q = %q, want hello", got)
	}
}

func TestEventToRequest_Headers(t *testing.T) {
	ev := events.LambdaFunctionURLRequest{
		RawPath: "/",
		Headers: map[string]string{
			"content-type":  "application/json",
			"x-axon-run-id": "run-123",
			"accept":        "application/json,text/html",
		},
		RequestContext: events.LambdaFunctionURLRequestContext{
			HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{Method: "POST", Path: "/"},
		},
	}

	req, err := eventToRequest(context.Background(), ev)
	if err != nil {
		t.Fatalf("eventToRequest: %v", err)
	}
	if got := req.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := req.Header.Get("X-Axon-Run-Id"); got != "run-123" {
		t.Errorf("X-Axon-Run-Id = %q", got)
	}
}

func TestEventToRequest_Cookies(t *testing.T) {
	ev := events.LambdaFunctionURLRequest{
		RawPath: "/",
		Cookies: []string{"session=abc123", "theme=dark"},
		RequestContext: events.LambdaFunctionURLRequestContext{
			HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{Method: "GET", Path: "/"},
		},
	}

	req, err := eventToRequest(context.Background(), ev)
	if err != nil {
		t.Fatalf("eventToRequest: %v", err)
	}
	session, err := req.Cookie("session")
	if err != nil {
		t.Fatalf("Cookie(session): %v", err)
	}
	if session.Value != "abc123" {
		t.Errorf("session = %q", session.Value)
	}
	theme, err := req.Cookie("theme")
	if err != nil {
		t.Fatalf("Cookie(theme): %v", err)
	}
	if theme.Value != "dark" {
		t.Errorf("theme = %q", theme.Value)
	}
}

func TestEventToRequest_PlainBody(t *testing.T) {
	ev := events.LambdaFunctionURLRequest{
		RawPath: "/echo",
		Body:    `{"hello":"world"}`,
		RequestContext: events.LambdaFunctionURLRequestContext{
			HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{Method: "POST", Path: "/echo"},
		},
	}

	req, err := eventToRequest(context.Background(), ev)
	if err != nil {
		t.Fatalf("eventToRequest: %v", err)
	}
	body, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if string(body) != `{"hello":"world"}` {
		t.Errorf("body = %q", body)
	}
	if req.ContentLength != int64(len(`{"hello":"world"}`)) {
		t.Errorf("ContentLength = %d", req.ContentLength)
	}
}

func TestEventToRequest_Base64Body(t *testing.T) {
	raw := []byte{0x00, 0x01, 0x02, 0xff}
	ev := events.LambdaFunctionURLRequest{
		RawPath:         "/upload",
		Body:            base64.StdEncoding.EncodeToString(raw),
		IsBase64Encoded: true,
		RequestContext: events.LambdaFunctionURLRequestContext{
			HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{Method: "POST", Path: "/upload"},
		},
	}

	req, err := eventToRequest(context.Background(), ev)
	if err != nil {
		t.Fatalf("eventToRequest: %v", err)
	}
	body, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if string(body) != string(raw) {
		t.Errorf("body bytes = %v, want %v", body, raw)
	}
}

func TestEventToRequest_ContextPropagated(t *testing.T) {
	type ctxKey string
	ctx := context.WithValue(context.Background(), ctxKey("trace"), "abc")
	ev := events.LambdaFunctionURLRequest{
		RawPath: "/",
		RequestContext: events.LambdaFunctionURLRequestContext{
			HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{Method: "GET", Path: "/"},
		},
	}

	req, err := eventToRequest(ctx, ev)
	if err != nil {
		t.Fatalf("eventToRequest: %v", err)
	}
	if got, _ := req.Context().Value(ctxKey("trace")).(string); got != "abc" {
		t.Errorf("ctx value = %q", got)
	}
}

func TestMount_WithStripBasePath(t *testing.T) {
	var seenPath string
	handler := Mount(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.Path
		w.WriteHeader(200)
	}), WithStripBasePath("/api/v1"))

	_, err := handler(context.Background(), events.LambdaFunctionURLRequest{
		RawPath: "/api/v1/hello",
		RequestContext: events.LambdaFunctionURLRequestContext{
			HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{Method: "GET", Path: "/api/v1/hello"},
		},
	})
	if err != nil {
		t.Fatalf("Mount handler: %v", err)
	}
	if seenPath != "/hello" {
		t.Errorf("path seen by handler = %q, want /hello", seenPath)
	}
}

func TestMount_WithStripBasePath_NonMatching(t *testing.T) {
	var seenPath string
	handler := Mount(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.Path
		w.WriteHeader(200)
	}), WithStripBasePath("/api/v1"))

	_, err := handler(context.Background(), events.LambdaFunctionURLRequest{
		RawPath: "/other/path",
		RequestContext: events.LambdaFunctionURLRequestContext{
			HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{Method: "GET", Path: "/other/path"},
		},
	})
	if err != nil {
		t.Fatalf("Mount handler: %v", err)
	}
	if seenPath != "/other/path" {
		t.Errorf("path seen by handler = %q, want unchanged /other/path", seenPath)
	}
}

func TestMount_DispatchesToHandler(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		w.Write([]byte(`{"greeting":"hello"}`))
	})

	handler := Mount(mux)
	resp, err := handler(context.Background(), events.LambdaFunctionURLRequest{
		RawPath: "/api/hello",
		RequestContext: events.LambdaFunctionURLRequestContext{
			HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{Method: "GET", Path: "/api/hello"},
		},
	})
	if err != nil {
		t.Fatalf("Mount handler: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d", resp.StatusCode)
	}
	if resp.Body != `{"greeting":"hello"}` {
		t.Errorf("Body = %q", resp.Body)
	}
	if resp.Headers["Content-Type"] != "application/json" {
		t.Errorf("Content-Type = %q", resp.Headers["Content-Type"])
	}
}

func TestMount_404FromMux(t *testing.T) {
	mux := http.NewServeMux()
	handler := Mount(mux)

	resp, err := handler(context.Background(), events.LambdaFunctionURLRequest{
		RawPath: "/missing",
		RequestContext: events.LambdaFunctionURLRequestContext{
			HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{Method: "GET", Path: "/missing"},
		},
	})
	if err != nil {
		t.Fatalf("Mount handler: %v", err)
	}
	if resp.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", resp.StatusCode)
	}
}

func TestMount_PassesBodyToHandler(t *testing.T) {
	var seen string
	handler := Mount(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		seen = string(b)
		w.WriteHeader(204)
	}))

	_, err := handler(context.Background(), events.LambdaFunctionURLRequest{
		RawPath: "/echo",
		Body:    `{"data":42}`,
		RequestContext: events.LambdaFunctionURLRequestContext{
			HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{Method: "POST", Path: "/echo"},
		},
	})
	if err != nil {
		t.Fatalf("Mount handler: %v", err)
	}
	if seen != `{"data":42}` {
		t.Errorf("body seen by handler = %q", seen)
	}
}

func TestResponseCapture_Default200(t *testing.T) {
	rw := newResponseWriter()
	rw.Write([]byte("hello"))

	resp := captureToResponse(rw)
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}
	if resp.Body != "hello" {
		t.Errorf("Body = %q, want hello", resp.Body)
	}
	if resp.IsBase64Encoded {
		t.Error("text body should not be base64-encoded")
	}
}

func TestResponseCapture_ExplicitStatus(t *testing.T) {
	rw := newResponseWriter()
	rw.WriteHeader(404)
	rw.Write([]byte("not found"))

	resp := captureToResponse(rw)
	if resp.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", resp.StatusCode)
	}
	if resp.Body != "not found" {
		t.Errorf("Body = %q", resp.Body)
	}
}

func TestResponseCapture_Headers(t *testing.T) {
	rw := newResponseWriter()
	rw.Header().Set("Content-Type", "application/json")
	rw.Header().Set("X-Request-ID", "req-42")
	rw.Write([]byte(`{"ok":true}`))

	resp := captureToResponse(rw)
	if resp.Headers["Content-Type"] != "application/json" {
		t.Errorf("Content-Type = %q", resp.Headers["Content-Type"])
	}
	if resp.Headers["X-Request-Id"] != "req-42" {
		t.Errorf("X-Request-Id = %q", resp.Headers["X-Request-Id"])
	}
}

func TestResponseCapture_SetCookieToCookies(t *testing.T) {
	rw := newResponseWriter()
	rw.Header().Add("Set-Cookie", "session=abc; Path=/; HttpOnly")
	rw.Header().Add("Set-Cookie", "theme=dark; Path=/")
	rw.Write(nil)

	resp := captureToResponse(rw)
	if len(resp.Cookies) != 2 {
		t.Fatalf("Cookies = %v, want 2", resp.Cookies)
	}
	if !strings.Contains(resp.Cookies[0], "session=abc") {
		t.Errorf("cookies[0] = %q", resp.Cookies[0])
	}
	if _, ok := resp.Headers["Set-Cookie"]; ok {
		t.Error("Set-Cookie should be moved to Cookies, not duplicated in Headers")
	}
}

func TestResponseCapture_BinaryContent(t *testing.T) {
	rw := newResponseWriter()
	rw.Header().Set("Content-Type", "image/png")
	raw := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	rw.Write(raw)

	resp := captureToResponse(rw)
	if !resp.IsBase64Encoded {
		t.Error("binary content should be base64-encoded")
	}
	decoded, err := base64.StdEncoding.DecodeString(resp.Body)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if string(decoded) != string(raw) {
		t.Errorf("decoded bytes = %v, want %v", decoded, raw)
	}
}

func TestResponseCapture_EmptyBody(t *testing.T) {
	rw := newResponseWriter()
	rw.WriteHeader(204)

	resp := captureToResponse(rw)
	if resp.StatusCode != 204 {
		t.Errorf("StatusCode = %d", resp.StatusCode)
	}
	if resp.Body != "" {
		t.Errorf("Body = %q, want empty", resp.Body)
	}
}

func TestEventToRequest_RemoteAddr(t *testing.T) {
	ev := events.LambdaFunctionURLRequest{
		RawPath: "/",
		RequestContext: events.LambdaFunctionURLRequestContext{
			HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{
				Method:   "GET",
				Path:     "/",
				SourceIP: "203.0.113.42",
			},
		},
	}

	req, err := eventToRequest(context.Background(), ev)
	if err != nil {
		t.Fatalf("eventToRequest: %v", err)
	}
	if !strings.HasPrefix(req.RemoteAddr, "203.0.113.42") {
		t.Errorf("RemoteAddr = %q, want prefix 203.0.113.42", req.RemoteAddr)
	}
}
