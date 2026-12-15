package middleware

import (
	"context"
	"maps"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

type responseHeaders struct {
	// headers is keyed by canonical header name.
	headers map[string]string
}

// NewResponseHeaders returns API Gateway v1 middleware that adds the given headers to every response. A header the
// handler has already set is left as it is. Header names are matched case-insensitively, so the names in headers must be
// unique ignoring case.
func NewResponseHeaders(headers map[string]string) WithResponse[events.APIGatewayProxyRequest, events.APIGatewayProxyResponse] {
	m := &responseHeaders{headers: make(map[string]string, len(headers))}
	for name, value := range headers {
		m.headers[http.CanonicalHeaderKey(name)] = value
	}
	return m
}

// NewSecurityResponseHeaders returns NewResponseHeaders with the security headers for a JSON API: by default the response
// can't be cached, framed, sniffed as another content type or load any content.
func NewSecurityResponseHeaders() WithResponse[events.APIGatewayProxyRequest, events.APIGatewayProxyResponse] {
	return NewResponseHeaders(map[string]string{
		"Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'",
		"Referrer-Policy":         "no-referrer",
		"X-Content-Type-Options":  "nosniff",
		"Permissions-Policy":      "camera=(), microphone=(), geolocation=()",
		"Cache-Control":           "no-store",
	})
}

func (m responseHeaders) Wrap(next func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error)) func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return func(ctx context.Context, event events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		resp, err := next(ctx, event)

		// Keep only the headers the handler hasn't set.
		missing := maps.Clone(m.headers)
		for name := range resp.Headers {
			delete(missing, http.CanonicalHeaderKey(name))
		}
		for name := range resp.MultiValueHeaders {
			delete(missing, http.CanonicalHeaderKey(name))
		}

		// Build a new map, as the handler may share its own between requests.
		headers := make(map[string]string, len(resp.Headers)+len(missing))
		maps.Copy(headers, resp.Headers)
		maps.Copy(headers, missing)
		resp.Headers = headers

		return resp, err
	}
}
