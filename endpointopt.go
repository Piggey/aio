package aio

import "fmt"

type endpointOpt func(ep *Endpoint)

// WithMiddlewares adds middlewares applied only to this endpoint.
// They run after the App and Group middlewares, right before the handler.
func WithMiddlewares(middlewares ...Middleware) endpointOpt {
	return func(ep *Endpoint) {
		ep.middlewares = append(ep.middlewares, middlewares...)
	}
}

func WithSummary(summary string) endpointOpt {
	return func(ep *Endpoint) {
		ep.summary = summary
	}
}

func WithDescription(description string) endpointOpt {
	return func(ep *Endpoint) {
		ep.description = description
	}
}

func WithTags(tags ...string) endpointOpt {
	return func(ep *Endpoint) {
		ep.tags = tags
	}
}

// WithSecurity declares in OpenAPI that the endpoint requires the security scheme named name,
// declared before with one of the With...Security options. scopes are needed only for OAuth2 and OpenID Connect.
// Every call adds an alternative - the client has to satisfy only one of them.
func WithSecurity(name string, scopes ...string) endpointOpt {
	return func(ep *Endpoint) {
		requirement := map[string][]string{
			name: append([]string{}, scopes...), // scopes are required, serialize as [] instead of null
		}
		ep.security = append(ep.security, requirement)
	}
}

// WithSuccessStatusCode sets the status code of the successful response, 200 by default. It has to be 2xx.
// With 204 No Content and 205 Reset Content the response has no body, so the Out type has to be an empty struct.
// Std handlers write the status themselves, for them it is only described in OpenAPI.
func WithSuccessStatusCode(statusCode int) endpointOpt {
	if statusCode < 200 || statusCode > 299 {
		panic(fmt.Sprintf("aio: success status code %d has to be 2xx", statusCode))
	}

	return func(ep *Endpoint) {
		ep.successStatusCode = statusCode
	}
}

// WithErrorStatusCodes declares HTTP status codes the endpoint may return an error with.
// Each of them is described in OpenAPI with the error type of the App (ProblemDetails by default, see WithErrorMapper).
func WithErrorStatusCodes(statusCodes ...int) endpointOpt {
	return func(ep *Endpoint) {
		ep.errorStatusCodes = append(ep.errorStatusCodes, statusCodes...)
	}
}

func WithDeprecated() endpointOpt {
	return func(ep *Endpoint) {
		ep.deprecated = true
	}
}
