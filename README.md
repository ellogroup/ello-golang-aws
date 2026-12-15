# Ello Go AWS common packages

Common packages for integration with AWS SDK and events

## API Gateway

Common packages for integration with API Gateway 

### Response

Helpers for generating API Gateway V1 responses with a status code and body

```go
// Return a plan text response
return response.New(http.StatusOK, "plain text")

// Return a JSON response
type respBody struct {
    Message string `json:"message"`
}
return response.NewJSON(http.StatusOK, respBody{Message: "json response"})
// NewJson is a deprecated alias kept for existing consumers - use NewJSON in new code.

// Return one of our known errors. NewErrorCode looks up code's predefined HTTP status, wire code,
// and message, so every caller reporting the same error produces the same response.
// Response body: {"code":"unauthorized","message":"Missing or invalid bearer token."}
return response.NewErrorCode(response.ErrorCodeUnauthorized)

// Override the default message when it can't carry details only the caller has (an id, a field
// name), or the status/fields, with the With* options.
// Response body: {"code":"validation_failed","message":"One or more query parameters were invalid."}
return response.NewErrorCode(response.ErrorCodeValidationFailed,
    response.WithErrorMessage("One or more query parameters were invalid."),
)

// Add field-level validation details with WithErrorFields. FieldErrorCode* constants are the
// predefined field-level codes for our APIs.
// Response body:
// {"code":"validation_failed","message":"One or more fields in the request body were invalid.","fields":[
//   {"code":"invalid_format","field":"email","message":"must be a valid email"}
// ]}
return response.NewErrorCode(response.ErrorCodeValidationFailed,
    response.WithErrorFields(response.NewErrorField("email", response.FieldErrorCodeInvalidFormat, "must be a valid email")),
)

// Return an error response outside any registered ErrorCode. code is distinct from the HTTP status
// and may be a string or any integer type.
// Response body: {"code":"invalid_brand","message":"unknown brand"}
return response.NewError(http.StatusBadRequest, "invalid_brand", "unknown brand")
```

Applications can register their own ErrorCodes so their own errors get the same one-call,
drift-free NewErrorCode ergonomics as the built-in ones - register once at startup (e.g. from an
init function), not per request:

```go
const ErrorCodeWidgetJammed response.ErrorCode = "widget_jammed"

func init() {
    response.MustRegisterErrorCode(ErrorCodeWidgetJammed, response.ErrorCodeDefinition{
        Status:  http.StatusConflict,
        Message: "The widget is jammed and cannot be processed.",
    })
}

// Anywhere in the application:
// Response body: {"code":"widget_jammed","message":"The widget is jammed and cannot be processed."}
return response.NewErrorCode(ErrorCodeWidgetJammed)
```

**Recommended pattern:** keep an application's `ErrorCode` constants and their `RegisterErrorCode`/
`MustRegisterErrorCode` calls together in one file (e.g. `internal/errors/codes.go`), registered from
that file's own `init()`, rather than spreading declarations across handlers - it's the one place to
look to see every error the application can return. The registry has no way to detect two *different*
concepts that happen to share a code string (only genuine redefinitions of the *same* code are
caught), so give custom codes distinctive, domain-specific names (`widget_jammed`, not `not_found`)
to keep them from colliding with another package's codes in the same binary.

## Lambda

Helpers to start a Lambda container with middleware. The middleware will be applied in the order they are found within 
the slice.

```go
// Start a lambda that does not return a response

// handler implements interface lambda.Handler[E any]
// middlewares is a slice of interface middleware.NoResponse[E any]
lambda.Start(handler, middlewares)

// Or...
lambda.Start(handler, middlewares, func() {
    // Callback(s) to run before lambda container is shut down
})

// Start a lambda that does return a response

// handler implements interface lambda.HandlerWithResponse[E, R any]
// middlewares is a slice of interface middleware.WithResponse[E, R any]
lambda.StartWithResponse(handler, middlewares)

// Or...
lambda.StartWithResponse(handler, middlewares, func() {
    // Callback(s) to run before lambda container is shut down
})
```

## Middleware

Middleware allows interaction with incoming events and outgoing responses.

The interfaces `middleware.NoResponse[E any]` and `middleware.WithResponse[E, R any]` can be implemented to add custom 
middleware.

### Context

The context middleware adds additional information to the context of each request using the 
github.com/ellogroup/ello-golang-ctx/logctx package. This includes at the very least a request id.

For API Gateway v1 requests the context also includes the method, domain and path of the request. The response is also 
updated to include the request id within the header `x-request-id`.

### Event Logger

The event logger middleware logs the event start and end using a `*slog.Logger`. The start log record contains the
event and the end log record contains the duration of the request.

For API Gateway v1 requests the end log record also contains the status code of the response.

By default, sensitive HTTP headers (`Authorization`, `Cookie`, `X-Api-Key`) and the request `Body` are automatically
redacted in the event start log record for the following event types: `APIGatewayProxyRequest`,
`APIGatewayV2HTTPRequest`, `ALBTargetGroupRequest`, `LambdaFunctionURLRequest`, and
`APIGatewayWebsocketProxyRequest`. The `Cookies` field is also redacted for event types that carry it as a
dedicated slice. The `Body` of each record in an `SQSEvent` is redacted as well (message attributes are kept).
Request/response and queue message bodies routinely carry customer PII, so redaction is on unless a route is known
not to need it.

`middleware.RedactEvent` is the default sanitiser. `RedactHTTPEvent` is the same function under its previous name and is
deprecated.

The log messages, levels, and event sanitization can be customised using functional options:

```go
logger := slog.Default()

middleware.NewEventLogger[E](logger)

middleware.NewEventLogger[E](logger,
    middleware.WithEventLoggerEventStartedMsg("Request started"),
    middleware.WithEventLoggerEventCompletedMsg("Request complete"),
    middleware.WithEventLoggerEventStartedLevel(slog.LevelInfo),
    middleware.WithEventLoggerEventCompletedLevel(slog.LevelInfo),
)

// WithEventLoggerSanitizer takes a Sanitizer - construct it once, outside the middleware
// chain, so any options it holds are applied once rather than re-processed on every event.

// A route that is genuinely public and bodyless-safe to log in full can preserve the body.
// *Redactor implements Sanitizer, so it can be passed directly:
middleware.NewEventLogger[events.APIGatewayProxyRequest](logger,
    middleware.WithEventLoggerSanitizer(middleware.NewRedactor(middleware.WithBodyNotRedacted())),
)

// A one-off closure over a known event type - TypedSanitizerFunc adapts it to Sanitizer:
middleware.NewEventLogger[events.APIGatewayProxyRequest](logger,
    middleware.WithEventLoggerSanitizer(middleware.TypedSanitizerFunc(func(e events.APIGatewayProxyRequest) any {
        redacted := middleware.RedactEvent(e)
        // additional custom logic...
        return redacted
    })),
)

// Anything more involved - implement Sanitizer yourself and pass it directly:
type myCustomSanitizer struct{ /* ... */ }
func (s *myCustomSanitizer) Sanitize(event any) any { /* ... */ return event }

middleware.NewEventLogger[events.APIGatewayProxyRequest](logger,
    middleware.WithEventLoggerSanitizer(&myCustomSanitizer{}),
)
```

### Content Type

The content type middleware only lets an API Gateway v1 request through when its `Content-Type` media type is
allowed. Any other request, including one with no `Content-Type`, gets a 415 built from
`response.ErrorCodeUnsupportedMedia`. Media types are compared case-insensitively and parameters are ignored, so
`application/json; charset=utf-8` matches `application/json`.

```go
middlewares := append(middleware.CommonAPIGatewayV1(logger), middleware.NewContentType("application/json"))

// Allow more media types, or return your own response instead of the default 415:
middleware.NewContentType("application/json",
    middleware.WithContentTypeAlsoAllowed("application/merge-patch+json"),
    middleware.WithContentTypeRejectedResponse(myUnsupportedMediaTypeResponse),
)
```

### Response Headers

The response headers middleware adds the given headers to every API Gateway v1 response. A header the handler has already
set is left as it is, so a handler can override any of them. Header names are matched case-insensitively.

`NewSecurityResponseHeaders` is the same middleware with the security headers for a JSON API already set:

| Header | Value |
| --- | --- |
| `Content-Security-Policy` | `default-src 'none'; frame-ancestors 'none'` |
| `Referrer-Policy` | `no-referrer` |
| `X-Content-Type-Options` | `nosniff` |
| `Permissions-Policy` | `camera=(), microphone=(), geolocation=()` |
| `Cache-Control` | `no-store` |

```go
// Put it before the middleware whose responses it should cover
middlewares := append(middleware.APIGatewayV1{middleware.NewSecurityResponseHeaders()}, middleware.CommonAPIGatewayV1(logger)...)

// Or set your own headers:
middleware.NewResponseHeaders(map[string]string{"Cache-Control": "max-age=300"})
```

Responses API Gateway returns itself (e.g. a 401 from an authorizer) never reach the Lambda, so they need the same
headers in the API Gateway configuration.

### Common

There are a selection of common middleware creators for different AWS events.

```go
logger := slog.Default()

middleswares := middleware.CommonS3(logger)

middleswares := middleware.CommonSNS(logger)

middleswares := middleware.CommonSQS(logger)

middleswares := middleware.CommonAPIGatewayV1(logger)
```

## Development

```shell
make build              # go build ./... — compiles the whole module
make format             # gofmt + go fix + goimports -local + go mod tidy
make static-tests       # golangci-lint + gosec + govulncheck
make unit-tests         # go test -v -cover ./...
make build-format-test  # all of the above
```

This repo includes the shared Ello AI-agent tooling (`AGENTS.md`, `CLAUDE.md`,
`.ai-context/`). `.ai-context` is a git submodule, auto-initialised by
`make build`/`make static-tests`/`make unit-tests` (skipped in CI). To pull the
latest shared standards/conventions/skills, run `make sync-ai-context`. To
seed `.agents/memory/` (progress, decisions, notes, tech debt) for a fresh
session, run `make init-memory`.
