package aio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Piggey/aio/internal/openapi"
	"github.com/stretchr/testify/assert"
)

func TestToHTTPError(t *testing.T) {
	errDomain := errors.New("domain error")
	conflict := Error(http.StatusConflict, "conflict", errDomain)

	tests := []struct {
		name string
		err  error
		want HTTPError
	}{
		{
			name: "HTTPError jest zwracany bez zmian",
			err:  ErrNotFound,
			want: HTTPError{Status: http.StatusNotFound, Title: "Not Found"},
		},
		{
			name: "HTTPError opakowany przez fmt.Errorf jest odnajdywany",
			err:  fmt.Errorf("app.binder.BindIn: %w", ErrBadRequest),
			want: HTTPError{Status: http.StatusBadRequest, Title: "Bad Request"},
		},
		{
			name: "HTTPError w errors.Join jest odnajdywany",
			err:  errors.Join(errDomain, conflict),
			want: conflict,
		},
		{
			name: "nieznany blad daje 500 z oryginalnym bledem w Err",
			err:  errDomain,
			want: HTTPError{Status: http.StatusInternalServerError, Title: "Internal Server Error", Err: errDomain},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, toHTTPError(tt.err))
		})
	}
}

func TestHTTPError(t *testing.T) {
	errDomain := errors.New("domain error")

	tests := []struct {
		name        string
		err         HTTPError
		wantMessage string
		wantUnwrap  error
	}{
		{
			name:        "bez bledu komunikatem jest tytul",
			err:         Error(http.StatusNotFound, "Not Found", nil),
			wantMessage: "Not Found",
			wantUnwrap:  nil,
		},
		{
			name:        "z bledem komunikat zawiera tytul i blad, ktory da sie odpakowac",
			err:         Error(http.StatusConflict, "conflict", errDomain),
			wantMessage: "conflict: domain error",
			wantUnwrap:  errDomain,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantMessage, tt.err.Error())
			assert.Equal(t, tt.wantUnwrap, tt.err.Unwrap())
		})
	}
}

func TestProblemDetailsMapper(t *testing.T) {
	conflict := Error(http.StatusConflict, "conflict", errors.New("domain error"))

	tests := []struct {
		name  string
		err   HTTPError
		debug bool
		want  ProblemDetails
	}{
		{
			name: "bez debug Detail jest pusty",
			err:  conflict,
			want: ProblemDetails{Title: "conflict", Status: http.StatusConflict},
		},
		{
			name:  "debug wpisuje tresc bledu do Detail",
			err:   conflict,
			debug: true,
			want:  ProblemDetails{Title: "conflict", Status: http.StatusConflict, Detail: "domain error"},
		},
		{
			name:  "debug bez bledu zostawia pusty Detail",
			err:   HTTPError{Status: http.StatusNotFound, Title: "Not Found"},
			debug: true,
			want:  ProblemDetails{Title: "Not Found", Status: http.StatusNotFound},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, problemDetailsMapper(context.Background(), tt.err, tt.debug))
		})
	}
}

type customError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Debug   bool   `json:"debug"`
}

func customErrorMapper(ctx context.Context, err HTTPError, debug bool) customError {
	return customError{Code: err.Status, Message: err.Title, Debug: debug}
}

func TestWithErrorMapper(t *testing.T) {
	app := New("test", "1.0.0", WithDebug(true), WithErrorMapper(customErrorMapper))
	app.Get("/items/{id}", func(ctx context.Context, in struct {
		ID int `path:"id"`
	}) (Empty, error) {
		return Empty{}, Error(http.StatusConflict, "conflict", errors.New("domain error"))
	}, WithErrorStatusCodes(http.StatusConflict))
	handler := app.intoHandler()

	tests := []struct {
		name     string
		method   string
		path     string
		wantCode int
		want     customError
	}{
		{
			name:     "blad handlera jest mapowany na wlasny typ",
			method:   http.MethodGet,
			path:     "/items/1",
			wantCode: http.StatusConflict,
			want:     customError{Code: http.StatusConflict, Message: "conflict", Debug: true},
		},
		{
			name:     "blad bindowania jest mapowany na wlasny typ",
			method:   http.MethodGet,
			path:     "/items/abc",
			wantCode: http.StatusBadRequest,
			want:     customError{Code: http.StatusBadRequest, Message: "Bad Request", Debug: true},
		},
		{
			name:     "nieznana sciezka jest mapowana na wlasny typ",
			method:   http.MethodGet,
			path:     "/nieznana",
			wantCode: http.StatusNotFound,
			want:     customError{Code: http.StatusNotFound, Message: "Not Found", Debug: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, nil)
			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantCode, rec.Code)
			got := customError{}
			err := json.Unmarshal(rec.Body.Bytes(), &got)
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}

	t.Run("openapi opisuje bledy wlasnym typem", func(t *testing.T) {
		got := app.oapi.openAPI.Paths["/items/{id}"].Get.Responses[http.StatusConflict].Content["application/json"].Schema.Ref
		assert.Equal(t, "#/components/schemas/aio.customError", got)
	})
}

func TestIntoMuxSchematBledu(t *testing.T) {
	tests := []struct {
		name     string
		appOpts  []appOpt
		wantName string
	}{
		{
			name:     "domyslny ProblemDetails trafia do schematow bez WithErrorStatusCodes",
			wantName: "aio.ProblemDetails",
		},
		{
			name:     "wlasny typ bledu trafia do schematow bez WithErrorStatusCodes",
			appOpts:  []appOpt{WithErrorMapper(customErrorMapper)},
			wantName: "aio.customError",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := New("test", "1.0.0", tt.appOpts...)
			app.Get("/items", func(context.Context, Empty) (Empty, error) { return Empty{}, nil })
			_ = app.intoMux()

			assert.Contains(t, app.oapi.openAPI.Components.Schemas, tt.wantName)
		})
	}
}

func TestWithSuccessStatusCode(t *testing.T) {
	type item struct {
		ID int `json:"id"`
	}

	app := New("test", "1.0.0")
	app.Post("/items", func(context.Context, Empty) (item, error) {
		return item{ID: 1}, nil
	}, WithSuccessStatusCode(http.StatusCreated))
	app.Delete("/items", func(context.Context, Empty) (Empty, error) {
		return Empty{}, nil
	}, WithSuccessStatusCode(http.StatusNoContent))
	app.Group("/group").Put("/items", func(context.Context, Empty) (item, error) {
		return item{ID: 2}, nil
	}, WithSuccessStatusCode(http.StatusAccepted))
	app.GetStd("/std", func(w http.ResponseWriter, r *http.Request) error {
		w.WriteHeader(http.StatusAccepted)
		return nil
	}, WithSuccessStatusCode(http.StatusAccepted))
	app.Get("/default", func(context.Context, Empty) (item, error) {
		return item{ID: 3}, nil
	})
	handler := app.intoHandler()

	tests := []struct {
		name        string
		method      string
		path        string
		operation   func(pathItem openapi.PathItem) *openapi.Operation
		wantCode    int
		wantBody    string
		wantContent bool
	}{
		{
			name:        "typowany endpoint odpowiada ustawionym statusem z cialem",
			method:      http.MethodPost,
			path:        "/items",
			operation:   func(pathItem openapi.PathItem) *openapi.Operation { return pathItem.Post },
			wantCode:    http.StatusCreated,
			wantBody:    `{"id":1}` + "\n",
			wantContent: true,
		},
		{
			name:      "204 odpowiada bez ciala",
			method:    http.MethodDelete,
			path:      "/items",
			operation: func(pathItem openapi.PathItem) *openapi.Operation { return pathItem.Delete },
			wantCode:  http.StatusNoContent,
			wantBody:  "",
		},
		{
			name:        "endpoint w grupie odpowiada ustawionym statusem",
			method:      http.MethodPut,
			path:        "/group/items",
			operation:   func(pathItem openapi.PathItem) *openapi.Operation { return pathItem.Put },
			wantCode:    http.StatusAccepted,
			wantBody:    `{"id":2}` + "\n",
			wantContent: true,
		},
		{
			name:      "endpoint Std jest opisany w openapi ustawionym statusem",
			method:    http.MethodGet,
			path:      "/std",
			operation: func(pathItem openapi.PathItem) *openapi.Operation { return pathItem.Get },
			wantCode:  http.StatusAccepted,
			wantBody:  "",
		},
		{
			name:        "bez opcji status to 200",
			method:      http.MethodGet,
			path:        "/default",
			operation:   func(pathItem openapi.PathItem) *openapi.Operation { return pathItem.Get },
			wantCode:    http.StatusOK,
			wantBody:    `{"id":3}` + "\n",
			wantContent: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, nil)
			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantCode, rec.Code)
			assert.Equal(t, tt.wantBody, rec.Body.String())

			responses := tt.operation(app.oapi.openAPI.Paths[tt.path]).Responses
			assert.Len(t, responses, 1)
			assert.Contains(t, responses, tt.wantCode)
			assert.Equal(t, tt.wantContent, responses[tt.wantCode].Content != nil)
		})
	}
}

func TestWithSuccessStatusCodeWalidacja(t *testing.T) {
	type item struct {
		ID int `json:"id"`
	}

	tests := []struct {
		name      string
		register  func(app *App)
		wantPanic string
	}{
		{
			name: "status spoza 2xx powoduje panic",
			register: func(app *App) {
				app.GetStd("/items", func(http.ResponseWriter, *http.Request) error { return nil }, WithSuccessStatusCode(http.StatusNotFound))
			},
			wantPanic: "aio: success status code 404 has to be 2xx",
		},
		{
			name: "204 z niepustym Out powoduje panic",
			register: func(app *App) {
				app.Delete("/items", func(context.Context, Empty) (item, error) { return item{}, nil }, WithSuccessStatusCode(http.StatusNoContent))
			},
			wantPanic: "aio: DELETE /items: Out type aio.item has to be an empty struct for status code 204",
		},
		{
			name: "205 z niepustym Out w grupie powoduje panic",
			register: func(app *App) {
				app.Group("/g").Post("/items", func(context.Context, Empty) (item, error) { return item{}, nil }, WithSuccessStatusCode(http.StatusResetContent))
			},
			wantPanic: "aio: POST /g/items: Out type aio.item has to be an empty struct for status code 205",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := New("test", "1.0.0")
			assert.PanicsWithValue(t, tt.wantPanic, func() { tt.register(app) })
		})
	}
}

func TestIntoHandlerNiedopasowaneZadania(t *testing.T) {
	app := New("test", "1.0.0", WithOpenAPIOptions(WithOpenAPI(false)))
	app.GetStd("/items/{id}", func(w http.ResponseWriter, r *http.Request) error {
		_, err := w.Write([]byte(r.PathValue("id")))
		return err
	})
	handler := app.intoHandler()

	tests := []struct {
		name      string
		method    string
		path      string
		wantCode  int
		wantAllow string
		wantPD    *ProblemDetails
		wantBody  string
	}{
		{
			name:     "dopasowany endpoint dostaje wartosci sciezki",
			method:   http.MethodGet,
			path:     "/items/42",
			wantCode: http.StatusOK,
			wantBody: "42",
		},
		{
			name:     "nieznana sciezka daje ProblemDetails 404",
			method:   http.MethodGet,
			path:     "/nieznana",
			wantCode: http.StatusNotFound,
			wantPD:   &ProblemDetails{Title: "Not Found", Status: http.StatusNotFound},
		},
		{
			name:      "niedozwolona metoda daje ProblemDetails 405 z naglowkiem Allow",
			method:    http.MethodPost,
			path:      "/items/42",
			wantCode:  http.StatusMethodNotAllowed,
			wantAllow: "GET, HEAD, OPTIONS",
			wantPD:    &ProblemDetails{Title: "Method Not Allowed", Status: http.StatusMethodNotAllowed},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, nil)
			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantCode, rec.Code)
			assert.Equal(t, tt.wantAllow, rec.Header().Get("Allow"))

			if tt.wantPD == nil {
				assert.Equal(t, tt.wantBody, rec.Body.String())
				return
			}

			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			pd := ProblemDetails{}
			err := json.Unmarshal(rec.Body.Bytes(), &pd)
			assert.NoError(t, err)
			assert.Equal(t, *tt.wantPD, pd)
		})
	}
}
