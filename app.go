package aio

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	pathpkg "path"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/Piggey/aio/internal/binder"
)

type Empty struct{}

type App struct {
	binder *binder.Binder
	oapi   oapi
	debug  bool
	prefix string

	errorMapper func(ctx context.Context, httperr HTTPError, debug bool) any

	middlewares  []Middleware
	endpointOpts []endpointOpt
	endpoints    []Endpoint
	groups       []Group
}

func New(name string, version string, appOpts ...appOpt) *App {
	app := App{
		oapi: defaultOAPI(name, version),
	}

	for _, appOpt := range appOpts {
		appOpt(&app)
	}

	if app.binder == nil {
		app.binder = binder.New()
	}

	if app.errorMapper == nil {
		WithErrorMapper(problemDetailsMapper)(&app)
	}

	return &app
}

// ErrorHandler answers the request with the status of the HTTPError found in err (500 if there is none)
// and the body created by the error mapper of the App.
func (app *App) ErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	httpErr := toHTTPError(err)
	body := app.errorMapper(r.Context(), httpErr, app.debug)
	_ = app.binder.BindOut(w, r, httpErr.Status, body)
}

func toHTTPError(err error) HTTPError {
	httpErr, ok := errors.AsType[HTTPError](err)
	if ok {
		return httpErr
	}

	return Error(http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), err)
}

// UseMiddleware adds middlewares to the endpoints and groups registered after the call.
func (app *App) UseMiddleware(middlewares ...Middleware) {
	app.middlewares = append(app.middlewares, middlewares...)
}

// UseEndpointOptions adds endpointOpts to the endpoints and groups registered after the call.
// They are applied before the options passed when registering the endpoint.
func (app *App) UseEndpointOptions(endpointOpts ...endpointOpt) {
	app.endpointOpts = append(app.endpointOpts, endpointOpts...)
}

func (app *App) Group(path string) *Group {
	g := Group{
		app:          app,
		parent:       nil,
		path:         app.getFullpath(path),
		middlewares:  slices.Clone(app.middlewares),
		endpointOpts: slices.Clone(app.endpointOpts),
	}

	app.groups = append(app.groups, g)
	return &g
}

func (app *App) Get[In, Out any](path string, handlerFunc func(context.Context, In) (Out, error), endpointOpts ...endpointOpt) {
	app.Register(http.MethodGet, path, handlerFunc, endpointOpts...)
}

func (app *App) Put[In, Out any](path string, handlerFunc func(context.Context, In) (Out, error), endpointOpts ...endpointOpt) {
	app.Register(http.MethodPut, path, handlerFunc, endpointOpts...)
}

func (app *App) Post[In, Out any](path string, handlerFunc func(context.Context, In) (Out, error), endpointOpts ...endpointOpt) {
	app.Register(http.MethodPost, path, handlerFunc, endpointOpts...)
}

func (app *App) Delete[In, Out any](path string, handlerFunc func(context.Context, In) (Out, error), endpointOpts ...endpointOpt) {
	app.Register(http.MethodDelete, path, handlerFunc, endpointOpts...)
}

func (app *App) Options[In, Out any](path string, handlerFunc func(context.Context, In) (Out, error), endpointOpts ...endpointOpt) {
	app.Register(http.MethodOptions, path, handlerFunc, endpointOpts...)
}

func (app *App) Head[In, Out any](path string, handlerFunc func(context.Context, In) (Out, error), endpointOpts ...endpointOpt) {
	app.Register(http.MethodHead, path, handlerFunc, endpointOpts...)
}

func (app *App) Patch[In, Out any](path string, handlerFunc func(context.Context, In) (Out, error), endpointOpts ...endpointOpt) {
	app.Register(http.MethodPatch, path, handlerFunc, endpointOpts...)
}

func (app *App) Trace[In, Out any](path string, handlerFunc func(context.Context, In) (Out, error), endpointOpts ...endpointOpt) {
	app.Register(http.MethodTrace, path, handlerFunc, endpointOpts...)
}

func (app *App) Query[In, Out any](path string, handlerFunc func(context.Context, In) (Out, error), endpointOpts ...endpointOpt) {
	app.Register("QUERY", path, handlerFunc, endpointOpts...)
}

func (app *App) Register[In, Out any](method string, path string, handlerFunc func(context.Context, In) (Out, error), endpointOpts ...endpointOpt) {
	fullpath := app.getFullpath(path)
	opts := slices.Concat(app.endpointOpts, endpointOpts)

	ep := app.newTypedEndpoint(method, fullpath, handlerFunc, app.middlewares, opts...)
	app.addEndpoint(ep)
}

func (app *App) GetStd(path string, handlerFunc HandlerFunc, endpointOpts ...endpointOpt) {
	app.RegisterStd(http.MethodGet, path, handlerFunc, endpointOpts...)
}

func (app *App) PutStd(path string, handlerFunc HandlerFunc, endpointOpts ...endpointOpt) {
	app.RegisterStd(http.MethodPut, path, handlerFunc, endpointOpts...)
}

func (app *App) PostStd(path string, handlerFunc HandlerFunc, endpointOpts ...endpointOpt) {
	app.RegisterStd(http.MethodPost, path, handlerFunc, endpointOpts...)
}

func (app *App) DeleteStd(path string, handlerFunc HandlerFunc, endpointOpts ...endpointOpt) {
	app.RegisterStd(http.MethodDelete, path, handlerFunc, endpointOpts...)
}

func (app *App) OptionsStd(path string, handlerFunc HandlerFunc, endpointOpts ...endpointOpt) {
	app.RegisterStd(http.MethodOptions, path, handlerFunc, endpointOpts...)
}

func (app *App) HeadStd(path string, handlerFunc HandlerFunc, endpointOpts ...endpointOpt) {
	app.RegisterStd(http.MethodHead, path, handlerFunc, endpointOpts...)
}

func (app *App) PatchStd(path string, handlerFunc HandlerFunc, endpointOpts ...endpointOpt) {
	app.RegisterStd(http.MethodPatch, path, handlerFunc, endpointOpts...)
}

func (app *App) TraceStd(path string, handlerFunc HandlerFunc, endpointOpts ...endpointOpt) {
	app.RegisterStd(http.MethodTrace, path, handlerFunc, endpointOpts...)
}

func (app *App) QueryStd(path string, handlerFunc HandlerFunc, endpointOpts ...endpointOpt) {
	app.RegisterStd("QUERY", path, handlerFunc, endpointOpts...)
}

func (app *App) RegisterStd(method string, path string, handlerFunc HandlerFunc, endpointOpts ...endpointOpt) {
	emptyType := reflect.TypeFor[Empty]()

	fullpath := app.getFullpath(path)
	opts := slices.Concat(app.endpointOpts, endpointOpts)

	ep := newEndpoint(method, fullpath, handlerFunc, http.StatusOK, emptyType, emptyType, app.middlewares, opts...)
	app.addEndpoint(ep)
}

func (app *App) getFullpath(path string) string {
	return pathpkg.Join(app.prefix, path)
}

func (app *App) Run(addr string) error {
	handler := app.intoHandler()

	slog.Debug("started listening", slog.String("addr", addr))
	return http.ListenAndServe(addr, handler)
}

func (app *App) RunTLS(addr string, certFile string, keyFile string) error {
	handler := app.intoHandler()

	slog.Debug("started listening", slog.String("addr", addr))
	return http.ListenAndServeTLS(addr, certFile, keyFile, handler)
}

func newEndpoint(method string, path string, handlerFunc HandlerFunc, successStatusCode int, inType reflect.Type, outType reflect.Type, middlewares []Middleware, endpointOpts ...endpointOpt) Endpoint {
	ep := Endpoint{
		method:            method,
		path:              path,
		handler:           handlerFunc,
		middlewares:       middlewares,
		successStatusCode: successStatusCode,
		inType:            inType,
		outType:           outType,
	}

	for _, opt := range endpointOpts {
		opt(&ep)
	}

	return ep
}

func (app *App) newTypedEndpoint[In, Out any](method string, path string, handlerFunc func(context.Context, In) (Out, error), middlewares []Middleware, endpointOpts ...endpointOpt) Endpoint {
	inType, outType, err := parseInOutTypes[In, Out](method, path)
	if err != nil {
		panic(err)
	}

	for _, field := range outParamsInBody(outType) {
		slog.Warn(
			"header or cookie field of the Out type is also written to the response body, tag it with `json:\"-\" xml:\"-\"`",
			slog.String("method", method),
			slog.String("path", path),
			slog.String("type", outType.String()),
			slog.String("field", field),
		)
	}

	statusCode := statusCodeFor(method, outType)
	handler := app.wrapHandlerFunc(handlerFunc, statusCode)

	return newEndpoint(method, path, handler, statusCode, inType, outType, middlewares, endpointOpts...)
}

func statusCodeFor(method string, outType reflect.Type) int {
	if !hasResponseBody(outType) {
		return http.StatusNoContent
	}

	if method == http.MethodPost {
		return http.StatusCreated
	}

	return http.StatusOK
}

func (app *App) addEndpoint(ep Endpoint) {
	app.endpoints = append(app.endpoints, ep)
	slog.Debug("registered endpoint", slog.String("method", ep.method), slog.String("path", ep.path))
}

func (app *App) wrapHandlerFunc[In, Out any](handlerFunc func(context.Context, In) (Out, error), successStatusCode int) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		var in In
		err := app.binder.BindIn(r, &in)
		if err != nil {
			return Error(http.StatusBadRequest, "Bad Request", err)
		}

		out, err := handlerFunc(r.Context(), in)
		if err != nil {
			return err
		}

		err = app.binder.BindOut(w, r, successStatusCode, out)
		if err != nil {
			return Error(http.StatusInternalServerError, "Response write failed", err)
		}

		return nil
	}
}

func (app *App) intoMux() *http.ServeMux {
	mux := http.NewServeMux()
	methodsByPath := make(map[string][]string, len(app.endpoints))

	if app.oapi.isEnabled {
		app.oapi.addErrorSchema()
	}

	for _, ep := range app.endpoints {
		pattern := fmt.Sprintf("%s %s", ep.method, ep.path)

		handler := ep.handler
		for _, mw := range ep.middlewares {
			handler = mw(handler)
		}

		mux.Handle(pattern, app.intoHTTPHandler(handler))
		methodsByPath[ep.path] = append(methodsByPath[ep.path], ep.method)

		if app.oapi.isEnabled {
			app.oapi.addEndpoint(ep)
		}
	}

	for path, methods := range methodsByPath {
		hasOptions := slices.ContainsFunc(methods, func(method string) bool {
			return method == http.MethodOptions
		})
		if hasOptions {
			continue
		}

		mux.Handle(fmt.Sprintf("%s %s", http.MethodOptions, path), preflightHandler(methods))
	}

	if app.oapi.isEnabled {
		mux.Handle(fmt.Sprintf("%s %s", http.MethodGet, app.oapi.schemaPath), app.oapi.schemaHandler())
		mux.Handle(fmt.Sprintf("%s %s", http.MethodGet, app.oapi.uiPath), app.oapi.uiHandler())

		slog.Debug("registered openAPI schema endpoint", slog.String("method", http.MethodGet), slog.String("path", app.oapi.schemaPath))
		slog.Debug("registered openAPI UI endpoint", slog.String("method", http.MethodGet), slog.String("path", app.oapi.uiPath))
	}

	return mux
}

func (app *App) intoHandler() http.Handler {
	start := time.Now()
	mux := app.intoMux()
	slog.Debug("generated HTTP ServeMux", slog.Duration("duration", time.Since(start)))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		notFoundOrNotAllowedHandler, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}

		rec := statusRecorder{header: http.Header{}}
		notFoundOrNotAllowedHandler.ServeHTTP(&rec, r)

		allow := rec.header.Get("Allow")
		if allow != "" {
			w.Header().Set("Allow", allow)
		}

		app.ErrorHandler(w, r, Error(rec.status, http.StatusText(rec.status), nil))
	})
}

type statusRecorder struct {
	header http.Header
	status int
}

func (rec *statusRecorder) Header() http.Header { return rec.header }

func (rec *statusRecorder) Write(b []byte) (int, error) {
	if rec.status == 0 {
		rec.status = http.StatusOK
	}

	return len(b), nil
}

func (rec *statusRecorder) WriteHeader(status int) {
	if rec.status == 0 {
		rec.status = status
	}
}

func (app *App) intoHTTPHandler(handler HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := handler(w, r)
		if err != nil {
			app.ErrorHandler(w, r, err)
		}
	})
}

func parseInOutTypes[In, Out any](method string, path string) (inType reflect.Type, outType reflect.Type, err error) {
	inType = reflect.TypeFor[In]()
	if inType.Kind() != reflect.Struct {
		return inType, outType, fmt.Errorf("aio: In type has to be a struct")
	}

	missing := checkPathParams(path, inType)
	if len(missing) > 0 {
		return inType, outType, fmt.Errorf("aio: %s %s: In type %s has no field with path tag for path params: %s", method, path, inType, strings.Join(missing, ", "))
	}

	inBody := inParamsInBody(inType)
	if len(inBody) > 0 {
		return inType, outType, fmt.Errorf("aio: %s %s: In type %s has path, query, header or cookie fields that the request body could overwrite, tag them with `json:\"-\" xml:\"-\"`: %s", method, path, inType, strings.Join(inBody, ", "))
	}

	outType = reflect.TypeFor[Out]()
	if outType.Kind() != reflect.Struct {
		return inType, outType, fmt.Errorf("aio: Out type has to be a struct")
	}

	return inType, outType, nil
}

// outParamsInBody returns the header and cookie fields of outType that json or xml would encode in the body.
func outParamsInBody(outType reflect.Type) []string {
	fields := []string{}
	for field := range outType.Fields() {
		if !field.IsExported() {
			continue
		}

		if field.Tag.Get(binder.TagHeader) == "" && field.Tag.Get(binder.TagCookie) == "" {
			continue
		}

		if field.Tag.Get("json") != "-" || field.Tag.Get("xml") != "-" {
			fields = append(fields, field.Name)
		}
	}

	return fields
}

// inParamsInBody returns the exported fields of inType bound from the path, query, headers or cookies
// that json or xml would also unmarshal from the request body.
func inParamsInBody(inType reflect.Type) []string {
	fields := []string{}
	for field := range inType.Fields() {
		if !field.IsExported() || !hasParamTag(field) {
			continue
		}

		if field.Tag.Get("json") != "-" || field.Tag.Get("xml") != "-" {
			fields = append(fields, field.Name)
		}
	}

	return fields
}

func preflightHandler(methods []string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", strings.Join(methods, ", "))
		w.WriteHeader(http.StatusNoContent)
	})
}
