package middleware

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/stretchr/testify/assert"
)

func TestResponseHeaders_Wrap(t *testing.T) {
	tests := []struct {
		name    string
		headers map[string]string
		resp    events.APIGatewayProxyResponse
		err     error
		want    events.APIGatewayProxyResponse
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name:    "added to the handler's headers",
			headers: map[string]string{"Cache-Control": "no-store"},
			resp:    events.APIGatewayProxyResponse{StatusCode: http.StatusOK, Headers: map[string]string{"Content-Type": "application/json"}, Body: "{}"},
			want:    events.APIGatewayProxyResponse{StatusCode: http.StatusOK, Headers: map[string]string{"Content-Type": "application/json", "Cache-Control": "no-store"}, Body: "{}"},
			wantErr: assert.NoError,
		},
		{
			name:    "no headers on the response, added",
			headers: map[string]string{"Cache-Control": "no-store"},
			resp:    events.APIGatewayProxyResponse{StatusCode: http.StatusNoContent},
			want:    events.APIGatewayProxyResponse{StatusCode: http.StatusNoContent, Headers: map[string]string{"Cache-Control": "no-store"}},
			wantErr: assert.NoError,
		},
		{
			name:    "handler set the same header in another case, handler's value kept",
			headers: map[string]string{"Cache-Control": "no-store"},
			resp:    events.APIGatewayProxyResponse{StatusCode: http.StatusOK, Headers: map[string]string{"cache-control": "max-age=300", "x-request-id": "id"}},
			want:    events.APIGatewayProxyResponse{StatusCode: http.StatusOK, Headers: map[string]string{"cache-control": "max-age=300", "x-request-id": "id"}},
			wantErr: assert.NoError,
		},
		{
			name:    "handler set the same header in multi-value headers, handler's value kept",
			headers: map[string]string{"Cache-Control": "no-store"},
			resp:    events.APIGatewayProxyResponse{StatusCode: http.StatusOK, MultiValueHeaders: map[string][]string{"cache-control": {"max-age=300"}, "Set-Cookie": {"a=1", "b=2"}}},
			want:    events.APIGatewayProxyResponse{StatusCode: http.StatusOK, Headers: map[string]string{}, MultiValueHeaders: map[string][]string{"cache-control": {"max-age=300"}, "Set-Cookie": {"a=1", "b=2"}}},
			wantErr: assert.NoError,
		},
		{
			name:    "configured in lower case, canonical name sent",
			headers: map[string]string{"cache-control": "no-store"},
			resp:    events.APIGatewayProxyResponse{StatusCode: http.StatusOK},
			want:    events.APIGatewayProxyResponse{StatusCode: http.StatusOK, Headers: map[string]string{"Cache-Control": "no-store"}},
			wantErr: assert.NoError,
		},
		{
			name:    "handler error, error returned",
			headers: map[string]string{"Cache-Control": "no-store"},
			err:     errors.New("boom"),
			want:    events.APIGatewayProxyResponse{Headers: map[string]string{"Cache-Control": "no-store"}},
			wantErr: assert.Error,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
				return tt.resp, tt.err
			}

			got, err := NewResponseHeaders(tt.headers).Wrap(next)(context.Background(), events.APIGatewayProxyRequest{})

			tt.wantErr(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestResponseHeaders_Wrap_DoesNotChangeTheHandlersMap(t *testing.T) {
	headers := map[string]string{"Content-Type": "application/json"}
	next := func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		return events.APIGatewayProxyResponse{Headers: headers}, nil
	}

	_, err := NewResponseHeaders(map[string]string{"Cache-Control": "no-store"}).Wrap(next)(context.Background(), events.APIGatewayProxyRequest{})

	assert.NoError(t, err)
	assert.Equal(t, map[string]string{"Content-Type": "application/json"}, headers)
}

func TestResponseHeaders_Wrap_KeepsHeadersBetweenRequests(t *testing.T) {
	responses := []events.APIGatewayProxyResponse{{Headers: map[string]string{"Cache-Control": "max-age=300"}}, {}}
	next := func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		resp := responses[0]
		responses = responses[1:]
		return resp, nil
	}
	handle := NewResponseHeaders(map[string]string{"Cache-Control": "no-store"}).Wrap(next)

	first, err := handle(context.Background(), events.APIGatewayProxyRequest{})
	assert.NoError(t, err)
	second, err := handle(context.Background(), events.APIGatewayProxyRequest{})
	assert.NoError(t, err)

	assert.Equal(t, map[string]string{"Cache-Control": "max-age=300"}, first.Headers)
	assert.Equal(t, map[string]string{"Cache-Control": "no-store"}, second.Headers)
}

func TestNewSecurityResponseHeaders(t *testing.T) {
	next := func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		return events.APIGatewayProxyResponse{StatusCode: http.StatusOK}, nil
	}

	got, err := NewSecurityResponseHeaders().Wrap(next)(context.Background(), events.APIGatewayProxyRequest{})

	assert.NoError(t, err)
	assert.Equal(t, map[string]string{
		"Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'",
		"Referrer-Policy":         "no-referrer",
		"X-Content-Type-Options":  "nosniff",
		"Permissions-Policy":      "camera=(), microphone=(), geolocation=()",
		"Cache-Control":           "no-store",
	}, got.Headers)
}
