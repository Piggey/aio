package aio

import (
	"context"
	"fmt"
	"reflect"

	"github.com/Piggey/aio/internal/binder"
	"github.com/go-playground/validator/v10"
)

type appOpt func(app *App)

func WithOpenAPIOptions(openapiOpts ...oapiOpt) appOpt {
	return func(app *App) {
		for _, openapiOpt := range openapiOpts {
			openapiOpt(&app.oapi)
		}
	}
}

// WithEndpointOptions applies endpointOpts to every endpoint of the App, including the ones in groups.
// They are applied before the options passed when registering the endpoint.
func WithEndpointOptions(endpointOpts ...endpointOpt) appOpt {
	return func(app *App) {
		app.endpointOpts = append(app.endpointOpts, endpointOpts...)
	}
}

// WithDebug is passed to the error mapper. The default ProblemDetailsMapper sends the error message
// in ProblemDetails.Detail only in debug, so internal errors don't leak to the client.
func WithDebug(debug bool) appOpt {
	return func(app *App) {
		app.debug = debug
	}
}

// WithErrorMapper sets how the error response body is created, ProblemDetailsMapper by default.
// mapper receives the HTTPError found in the returned error (500 if there is none),
// including the errors created by aio itself (bad request, not found, method not allowed).
// The response status is always HTTPError.Status. E describes the error responses in OpenAPI
// and has to be a struct.
func WithErrorMapper[E any](mapper func(ctx context.Context, httperr HTTPError, debug bool) E) appOpt {
	errorType := reflect.TypeFor[E]()
	if errorType.Kind() != reflect.Struct {
		panic(fmt.Sprintf("aio: error mapper type %s has to be a struct", errorType))
	}

	return func(app *App) {
		app.errorMapper = func(ctx context.Context, httperr HTTPError, debug bool) any {
			return mapper(ctx, httperr, debug)
		}

		app.oapi.errorType = errorType
	}
}

// WithPrefix prepends prefix to the path of every endpoint of the App, including the ones in groups.
// For example with prefix "/api" the endpoint "/test" is served at "/api/test".
func WithPrefix(prefix string) appOpt {
	return func(app *App) {
		app.prefix = prefix
	}
}

func WithValidator(validate *validator.Validate) appOpt {
	return func(app *App) {
		app.binder = binder.New(binder.WithValidator(validate))
	}
}
