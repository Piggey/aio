package aio

import (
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

// WithDebug sends the error message in ProblemDetails.Detail.
// Without it Detail is always empty, so internal errors don't leak to the client.
func WithDebug(debug bool) appOpt {
	return func(app *App) {
		app.debug = debug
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
