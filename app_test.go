package aio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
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
		ID int `path:"id" json:"-" xml:"-"`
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

func TestSuccessStatusCodeFor(t *testing.T) {
	type item struct {
		ID int `json:"id"`
	}

	tests := []struct {
		name    string
		method  string
		outType reflect.Type
		want    int
	}{
		{name: "POST z cialem daje 201", method: http.MethodPost, outType: reflect.TypeFor[item](), want: http.StatusCreated},
		{name: "POST z pustym Out daje 204", method: http.MethodPost, outType: reflect.TypeFor[Empty](), want: http.StatusNoContent},
		{name: "GET z cialem daje 200", method: http.MethodGet, outType: reflect.TypeFor[item](), want: http.StatusOK},
		{name: "PUT z cialem daje 200", method: http.MethodPut, outType: reflect.TypeFor[item](), want: http.StatusOK},
		{name: "DELETE z pustym Out daje 204", method: http.MethodDelete, outType: reflect.TypeFor[Empty](), want: http.StatusNoContent},
		{name: "anonimowy pusty struct daje 204", method: http.MethodGet, outType: reflect.TypeFor[struct{}](), want: http.StatusNoContent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, statusCodeFor(tt.method, tt.outType))
		})
	}
}

func TestStatusSukcesu(t *testing.T) {
	type item struct {
		ID int `json:"id"`
	}

	app := New("test", "1.0.0")
	app.Post("/items", func(context.Context, Empty) (item, error) {
		return item{ID: 1}, nil
	})
	app.Delete("/items", func(context.Context, Empty) (Empty, error) {
		return Empty{}, nil
	})
	app.Group("/group").Post("/items", func(context.Context, Empty) (item, error) {
		return item{ID: 2}, nil
	})
	app.GetStd("/std", func(w http.ResponseWriter, r *http.Request) error {
		return nil
	})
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
			name:        "POST z cialem odpowiada 201",
			method:      http.MethodPost,
			path:        "/items",
			operation:   func(pathItem openapi.PathItem) *openapi.Operation { return pathItem.Post },
			wantCode:    http.StatusCreated,
			wantBody:    `{"id":1}` + "\n",
			wantContent: true,
		},
		{
			name:      "pusty Out odpowiada 204 bez ciala",
			method:    http.MethodDelete,
			path:      "/items",
			operation: func(pathItem openapi.PathItem) *openapi.Operation { return pathItem.Delete },
			wantCode:  http.StatusNoContent,
			wantBody:  "",
		},
		{
			name:        "POST w grupie odpowiada 201",
			method:      http.MethodPost,
			path:        "/group/items",
			operation:   func(pathItem openapi.PathItem) *openapi.Operation { return pathItem.Post },
			wantCode:    http.StatusCreated,
			wantBody:    `{"id":2}` + "\n",
			wantContent: true,
		},
		{
			name:      "endpoint Std jest opisany w openapi jako 200",
			method:    http.MethodGet,
			path:      "/std",
			operation: func(pathItem openapi.PathItem) *openapi.Operation { return pathItem.Get },
			wantCode:  http.StatusOK,
			wantBody:  "",
		},
		{
			name:        "GET z cialem odpowiada 200",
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

func TestNaglowkiICiasteczkaOdpowiedzi(t *testing.T) {
	type created struct {
		ID       int    `json:"id"`
		Location string `header:"Location" json:"-" xml:"-"`
		Session  string `cookie:"session" json:"-" xml:"-"`
	}

	type redirect struct {
		Location string `header:"Location" json:"-" xml:"-"`
	}

	app := New("test", "1.0.0")
	app.Post("/items", func(context.Context, Empty) (created, error) {
		return created{ID: 1, Location: "/items/1", Session: "abc"}, nil
	})
	app.Put("/items", func(context.Context, Empty) (redirect, error) {
		return redirect{Location: "/items/2"}, nil
	})
	handler := app.intoHandler()

	tests := []struct {
		name         string
		method       string
		wantCode     int
		wantBody     string
		wantLocation string
		wantCookie   string
	}{
		{name: "cialo bez pol naglowkow", method: http.MethodPost, wantCode: http.StatusCreated, wantBody: `{"id":1}` + "\n", wantLocation: "/items/1", wantCookie: "session=abc"},
		{name: "same naglowki daja 204", method: http.MethodPut, wantCode: http.StatusNoContent, wantBody: "", wantLocation: "/items/2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, "/items", nil))

			assert.Equal(t, tt.wantCode, rec.Code)
			assert.Equal(t, tt.wantBody, rec.Body.String())
			assert.Equal(t, tt.wantLocation, rec.Header().Get("Location"))
			assert.Equal(t, tt.wantCookie, rec.Header().Get("Set-Cookie"))
		})
	}
}

func TestOutParamsInBody(t *testing.T) {
	type out struct {
		ID       int    `json:"id" header:"X-ID"`
		Location string `header:"Location"`
		JSONOnly string `header:"X-Json" json:"-"`
		Hidden   string `header:"X-Hidden" json:"-" xml:"-"`
		Session  string `cookie:"session" json:"-" xml:"-"`
		Theme    string `cookie:"theme" xml:"-"`
		Body     string `json:"body"`
		private  string `header:"X-Private"`
	}

	assert.Equal(t, []string{"ID", "Location", "JSONOnly", "Theme"}, outParamsInBody(reflect.TypeFor[out]()))
}

func TestInParamsInBody(t *testing.T) {
	type in struct {
		ID      int    `path:"id"`
		Limit   int    `query:"limit" json:"-"`
		Token   string `header:"X-Token" xml:"-"`
		Session string `cookie:"session" json:"-" xml:"-"`
		Hidden  string `header:"X-Hidden" json:"-" xml:"-"`
		Name    string `json:"name"`
		private string `query:"private"`
	}

	assert.Equal(t, []string{"ID", "Limit", "Token", "Session"}, inParamsInBody(reflect.TypeFor[in]()))
}

func TestRegisterPanikujeGdyParametrMozeBycNadpisanyCialem(t *testing.T) {
	app := New("test", "1.0.0")

	assert.Panics(t, func() {
		app.Post("/items/{id}", func(ctx context.Context, in struct {
			ID   int    `path:"id"`
			Name string `json:"name"`
		}) (Empty, error) {
			return Empty{}, nil
		})
	})

	assert.NotPanics(t, func() {
		app.Post("/items/{id}", func(ctx context.Context, in struct {
			ID   int    `path:"id" json:"-" xml:"-"`
			Name string `json:"name"`
		}) (Empty, error) {
			return Empty{}, nil
		})
	})
}

func TestBodyNieNadpisujeParametrowSciezki(t *testing.T) {
	type in struct {
		ID   int    `path:"id" json:"-" xml:"-"`
		Name string `json:"name" xml:"name"`
	}

	tests := []struct {
		name        string
		contentType string
		body        string
	}{
		{name: "json", contentType: "application/json", body: `{"ID":999,"id":999,"name":"x"}`},
		{name: "xml", contentType: "application/xml", body: `<in><ID>999</ID><name>x</name></in>`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := New("test", "1.0.0", WithOpenAPIOptions(WithOpenAPI(false)))
			var got in
			app.Post("/items/{id}", func(ctx context.Context, in in) (Empty, error) {
				got = in
				return Empty{}, nil
			})

			req := httptest.NewRequest(http.MethodPost, "/items/42", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			rec := httptest.NewRecorder()
			app.intoHandler().ServeHTTP(rec, req)

			assert.Equal(t, http.StatusNoContent, rec.Code)
			assert.Equal(t, in{ID: 42, Name: "x"}, got)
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
