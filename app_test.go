package aio

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProblemDetailsFor(t *testing.T) {
	errDomain := errors.New("domain error")
	conflict := Error(http.StatusConflict, "conflict", errDomain)

	tests := []struct {
		name  string
		err   error
		debug bool
		want  ProblemDetails
	}{
		{
			name: "ProblemDetails jest zwracany bez zmian",
			err:  ErrNotFound,
			want: ProblemDetails{Title: "Not Found", Status: http.StatusNotFound},
		},
		{
			name: "ProblemDetails opakowany przez fmt.Errorf jest odnajdywany",
			err:  fmt.Errorf("app.binder.BindIn: %w", ErrBadRequest),
			want: ProblemDetails{Title: "Bad Request", Status: http.StatusBadRequest},
		},
		{
			name: "ProblemDetails w errors.Join jest odnajdywany",
			err:  errors.Join(errDomain, conflict),
			want: ProblemDetails{Title: "conflict", Status: http.StatusConflict},
		},
		{
			name: "nieznany blad daje 500",
			err:  errDomain,
			want: ProblemDetails{Title: "Internal Server Error", Status: http.StatusInternalServerError},
		},
		{
			name:  "debug zachowuje Detail z ProblemDetails",
			err:   conflict,
			debug: true,
			want:  ProblemDetails{Title: "conflict", Status: http.StatusConflict, Detail: "domain error"},
		},
		{
			name:  "debug wpisuje tresc nieznanego bledu do Detail",
			err:   errDomain,
			debug: true,
			want:  ProblemDetails{Title: "Internal Server Error", Status: http.StatusInternalServerError, Detail: "domain error"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, problemDetailsFor(tt.err, tt.debug))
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
