package faas

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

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
