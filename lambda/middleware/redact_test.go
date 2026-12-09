package middleware

import (
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/stretchr/testify/assert"
)

func TestRedactEvent(t *testing.T) {
	type testCase struct {
		name  string
		event any
		want  any
	}
	tests := []testCase{
		{
			name: "APIGatewayProxyRequest, sensitive headers and body redacted, non-sensitive headers preserved",
			event: events.APIGatewayProxyRequest{
				Path: "/test",
				Headers: map[string]string{
					"Authorization": "Bearer secret",
					"Cookie":        "session=abc",
					"X-Api-Key":     "key123",
					"Content-Type":  "application/json",
				},
				MultiValueHeaders: map[string][]string{
					"Authorization": {"Bearer secret"},
					"Cookie":        {"session=abc", "other=xyz"},
					"Accept":        {"application/json"},
				},
				Body: `{"email":"jane@example.com"}`,
			},
			want: events.APIGatewayProxyRequest{
				Path: "/test",
				Headers: map[string]string{
					"Authorization": redactedValue,
					"Cookie":        redactedValue,
					"X-Api-Key":     redactedValue,
					"Content-Type":  "application/json",
				},
				MultiValueHeaders: map[string][]string{
					"Authorization": {redactedValue},
					"Cookie":        {redactedValue},
					"Accept":        {"application/json"},
				},
				Body: redactedValue,
			},
		},
		{
			name:  "APIGatewayProxyRequest, empty body left empty",
			event: events.APIGatewayProxyRequest{Path: "/test"},
			want:  events.APIGatewayProxyRequest{Path: "/test"},
		},
		{
			name: "APIGatewayProxyRequest, case-insensitive header matching",
			event: events.APIGatewayProxyRequest{
				Headers: map[string]string{
					"authorization": "Bearer secret",
					"COOKIE":        "session=abc",
					"x-api-key":     "key123",
				},
			},
			want: events.APIGatewayProxyRequest{
				Headers: map[string]string{
					"authorization": redactedValue,
					"COOKIE":        redactedValue,
					"x-api-key":     redactedValue,
				},
			},
		},
		{
			name:  "APIGatewayProxyRequest, nil headers returned as nil",
			event: events.APIGatewayProxyRequest{Path: "/test"},
			want:  events.APIGatewayProxyRequest{Path: "/test"},
		},
		{
			name: "APIGatewayV2HTTPRequest, sensitive headers, cookies, and body redacted",
			event: events.APIGatewayV2HTTPRequest{
				RawPath: "/test",
				Headers: map[string]string{
					"Authorization": "Bearer secret",
					"Content-Type":  "application/json",
				},
				Cookies: []string{"session=abc", "other=xyz"},
				Body:    `{"email":"jane@example.com"}`,
			},
			want: events.APIGatewayV2HTTPRequest{
				RawPath: "/test",
				Headers: map[string]string{
					"Authorization": redactedValue,
					"Content-Type":  "application/json",
				},
				Cookies: []string{redactedValue},
				Body:    redactedValue,
			},
		},
		{
			name: "APIGatewayV2HTTPRequest, empty cookies not modified",
			event: events.APIGatewayV2HTTPRequest{
				Headers: map[string]string{"Authorization": "Bearer secret"},
			},
			want: events.APIGatewayV2HTTPRequest{
				Headers: map[string]string{"Authorization": redactedValue},
			},
		},
		{
			name: "ALBTargetGroupRequest, sensitive headers and body redacted",
			event: events.ALBTargetGroupRequest{
				Path: "/test",
				Headers: map[string]string{
					"Authorization": "Bearer secret",
					"Content-Type":  "application/json",
				},
				MultiValueHeaders: map[string][]string{
					"Cookie": {"session=abc"},
					"Accept": {"application/json"},
				},
				Body: `{"email":"jane@example.com"}`,
			},
			want: events.ALBTargetGroupRequest{
				Path: "/test",
				Headers: map[string]string{
					"Authorization": redactedValue,
					"Content-Type":  "application/json",
				},
				MultiValueHeaders: map[string][]string{
					"Cookie": {redactedValue},
					"Accept": {"application/json"},
				},
				Body: redactedValue,
			},
		},
		{
			name: "LambdaFunctionURLRequest, sensitive headers, cookies, and body redacted",
			event: events.LambdaFunctionURLRequest{
				RawPath: "/test",
				Headers: map[string]string{
					"Authorization": "Bearer secret",
					"Content-Type":  "application/json",
				},
				Cookies: []string{"session=abc"},
				Body:    `{"email":"jane@example.com"}`,
			},
			want: events.LambdaFunctionURLRequest{
				RawPath: "/test",
				Headers: map[string]string{
					"Authorization": redactedValue,
					"Content-Type":  "application/json",
				},
				Cookies: []string{redactedValue},
				Body:    redactedValue,
			},
		},
		{
			name: "APIGatewayWebsocketProxyRequest, sensitive headers and body redacted",
			event: events.APIGatewayWebsocketProxyRequest{
				Headers: map[string]string{
					"Authorization": "Bearer secret",
					"Content-Type":  "application/json",
				},
				MultiValueHeaders: map[string][]string{
					"Cookie": {"session=abc"},
				},
				Body: `{"email":"jane@example.com"}`,
			},
			want: events.APIGatewayWebsocketProxyRequest{
				Headers: map[string]string{
					"Authorization": redactedValue,
					"Content-Type":  "application/json",
				},
				MultiValueHeaders: map[string][]string{
					"Cookie": {redactedValue},
				},
				Body: redactedValue,
			},
		},
		{
			name: "SQSEvent, record bodies redacted, other fields and attributes preserved",
			event: events.SQSEvent{Records: []events.SQSMessage{
				{
					MessageId:         "m-1",
					Body:              `{"email":"jane@example.com"}`,
					Attributes:        map[string]string{"SentTimestamp": "1"},
					MessageAttributes: map[string]events.SQSMessageAttribute{"batchId": {StringValue: new("b-1")}},
				},
				{MessageId: "m-2", Body: `{"email":"john@example.com"}`},
			}},
			want: events.SQSEvent{Records: []events.SQSMessage{
				{
					MessageId:         "m-1",
					Body:              redactedValue,
					Attributes:        map[string]string{"SentTimestamp": "1"},
					MessageAttributes: map[string]events.SQSMessageAttribute{"batchId": {StringValue: new("b-1")}},
				},
				{MessageId: "m-2", Body: redactedValue},
			}},
		},
		{
			name:  "SQSEvent, empty body left empty",
			event: events.SQSEvent{Records: []events.SQSMessage{{MessageId: "m-1"}}},
			want:  events.SQSEvent{Records: []events.SQSMessage{{MessageId: "m-1"}}},
		},
		{
			name:  "SQSEvent, empty records left empty",
			event: events.SQSEvent{Records: []events.SQSMessage{}},
			want:  events.SQSEvent{Records: []events.SQSMessage{}},
		},
		{
			name:  "SQSEvent, nil records left nil",
			event: events.SQSEvent{},
			want:  events.SQSEvent{},
		},
		{
			name:  "other event type passed through unchanged",
			event: events.S3Event{Records: []events.S3EventRecord{{EventName: "ObjectCreated:Put"}}},
			want:  events.S3Event{Records: []events.S3EventRecord{{EventName: "ObjectCreated:Put"}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, RedactEvent(tt.event), "RedactEvent(%v)", tt.event)
			assert.Equalf(t, tt.want, RedactHTTPEvent(tt.event), "RedactHTTPEvent(%v) should match RedactEvent", tt.event)
		})
	}
}

func TestRedactEvent_doesNotMutateOriginal(t *testing.T) {
	original := events.APIGatewayProxyRequest{
		Headers: map[string]string{"Authorization": "Bearer secret"},
	}

	RedactEvent(original)

	assert.Equal(t, "Bearer secret", original.Headers["Authorization"])
}

func TestRedactEvent_doesNotMutateOriginalSQSEvent(t *testing.T) {
	original := events.SQSEvent{Records: []events.SQSMessage{{Body: `{"email":"jane@example.com"}`}}}

	RedactEvent(original)

	assert.Equal(t, `{"email":"jane@example.com"}`, original.Records[0].Body)
}

func TestNewRedactor_Sanitize_SQSEvent(t *testing.T) {
	event := events.SQSEvent{Records: []events.SQSMessage{{MessageId: "m-1", Body: `{"status":"ok"}`}}}

	t.Run("default options redact the body", func(t *testing.T) {
		want := events.SQSEvent{Records: []events.SQSMessage{{MessageId: "m-1", Body: redactedValue}}}
		assert.Equal(t, want, NewRedactor().Sanitize(event))
	})

	t.Run("WithBodyNotRedacted preserves the body", func(t *testing.T) {
		assert.Equal(t, event, NewRedactor(WithBodyNotRedacted()).Sanitize(event))
	})
}

func TestNewRedactor_Sanitize(t *testing.T) {
	event := events.APIGatewayProxyRequest{
		Headers: map[string]string{"Authorization": "Bearer secret"},
		Body:    `{"status":"ok"}`,
	}

	t.Run("default options match RedactEvent", func(t *testing.T) {
		assert.Equal(t, RedactEvent(event), NewRedactor().Sanitize(event))
	})

	t.Run("WithBodyNotRedacted preserves body", func(t *testing.T) {
		want := events.APIGatewayProxyRequest{
			Headers: map[string]string{"Authorization": redactedValue},
			Body:    `{"status":"ok"}`,
		}
		assert.Equal(t, want, NewRedactor(WithBodyNotRedacted()).Sanitize(event))
	})

	t.Run("options are applied once at construction, not per Sanitize call", func(t *testing.T) {
		redactor := NewRedactor(WithBodyNotRedacted())
		for range 3 {
			got, ok := redactor.Sanitize(event).(events.APIGatewayProxyRequest)
			assert.True(t, ok)
			assert.Equal(t, `{"status":"ok"}`, got.Body)
		}
	})

	t.Run("implements Sanitizer", func(_ *testing.T) {
		var _ Sanitizer = NewRedactor()
	})
}
