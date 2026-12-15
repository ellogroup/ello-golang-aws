package middleware

import (
	"context"
	"maps"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

type responseHeaders struct {
	// headers is keyed by canonical header name
	headers map[string]string
}

// NewResponseHeaders returns API Gateway v1 middleware that sets the given headers on every response. A value the
// handler set for one of these headers is replaced. Header names are matched case-insensitively.
func NewResponseHeaders(headers map[string]string) WithResponse[events.APIGatewayProxyRequest, events.APIGatewayProxyResponse] {
	m := &responseHeaders{headers: make(map[string]string, len(headers))}
	for name, value := range headers {
		m.headers[http.CanonicalHeaderKey(name)] = value
	}
	return m
}

// NewSecurityHeaders returns NewResponseHeaders with the security headers for a JSON API: the response can't be
// cached, framed, sniffed as another content type or load any content.
func NewSecurityHeaders() WithResponse[events.APIGatewayProxyRequest, events.APIGatewayProxyResponse] {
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

		// Build new maps, as the handler may share its own between requests
		headers := make(map[string]string, len(resp.Headers)+len(m.headers))
		for name, value := range resp.Headers {
			if !m.sets(name) {
				headers[name] = value
			}
		}
		maps.Copy(headers, m.headers)
		resp.Headers = headers

		if resp.MultiValueHeaders != nil {
			multiValueHeaders := make(map[string][]string, len(resp.MultiValueHeaders))
			for name, values := range resp.MultiValueHeaders {
				if !m.sets(name) {
					multiValueHeaders[name] = values
				}
			}
			resp.MultiValueHeaders = multiValueHeaders
		}

		return resp, err
	}
}

func (m responseHeaders) sets(name string) bool {
	_, ok := m.headers[http.CanonicalHeaderKey(name)]
	return ok
}
