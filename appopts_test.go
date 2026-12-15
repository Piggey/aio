package aio

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWithPrefix(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) error { return nil }

	tests := []struct {
		name     string
		prefix   string
		register func(app *App)
		want     string
		wantTags []string
	}{
		{
			name:     "brak prefiksu nie zmienia sciezki",
			prefix:   "",
			register: func(app *App) { app.GetStd("/test", handler) },
			want:     "/test",
		},
		{
			name:     "prefiks jest doklejany do endpointu aplikacji",
			prefix:   "/api",
			register: func(app *App) { app.GetStd("/test", handler) },
			want:     "/api/test",
		},
		{
			name:     "nadmiarowe ukosniki sa usuwane",
			prefix:   "/api/",
			register: func(app *App) { app.GetStd("/test", handler) },
			want:     "/api/test",
		},
		{
			name:     "prefiks jest doklejany do typowanego endpointu",
			prefix:   "/api",
			register: func(app *App) { app.Get("/typed", func(context.Context, Empty) (Empty, error) { return Empty{}, nil }) },
			want:     "/api/typed",
		},
		{
			name:     "prefiks jest doklejany do sciezki grupy",
			prefix:   "/api",
			register: func(app *App) { app.Group("/users").GetStd("/{id}", handler) },
			want:     "/api/users/{id}",
			wantTags: []string{"/api/users"},
		},
		{
			name:     "podgrupa dziedziczy prefiks raz",
			prefix:   "/api",
			register: func(app *App) { app.Group("/users").Group("/admins").GetStd("/{id}", handler) },
			want:     "/api/users/admins/{id}",
			wantTags: []string{"/api/users/admins"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := New("test", "1.0.0", WithPrefix(tt.prefix), WithOpenAPIOptions(WithOpenAPI(false)))
			tt.register(app)

			assert.Len(t, app.endpoints, 1)
			assert.Equal(t, tt.want, app.endpoints[0].path)
			assert.Equal(t, tt.wantTags, app.endpoints[0].tags)
		})
	}
}

func TestWithErrorMapperTypWalidacja(t *testing.T) {
	tests := []struct {
		name      string
		opt       func() appOpt
		wantPanic string
	}{
		{
			name: "struct jest akceptowany",
			opt:  func() appOpt { return WithErrorMapper(problemDetailsMapper) },
		},
		{
			name: "string powoduje panic",
			opt: func() appOpt {
				return WithErrorMapper(func(context.Context, HTTPError, bool) string { return "" })
			},
			wantPanic: "aio: error mapper type string has to be a struct",
		},
		{
			name: "wskaznik na struct powoduje panic",
			opt: func() appOpt {
				return WithErrorMapper(func(context.Context, HTTPError, bool) *ProblemDetails { return nil })
			},
			wantPanic: "aio: error mapper type *aio.ProblemDetails has to be a struct",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantPanic == "" {
				assert.NotPanics(t, func() { tt.opt() })
				return
			}

			assert.PanicsWithValue(t, tt.wantPanic, func() { tt.opt() })
		})
	}
}

func TestWithPrefixRouting(t *testing.T) {
	app := New("test", "1.0.0", WithPrefix("/api"), WithOpenAPIOptions(WithOpenAPI(false)))
	app.GetStd("/test", func(w http.ResponseWriter, r *http.Request) error {
		w.WriteHeader(http.StatusNoContent)
		return nil
	})
	handler := app.intoHandler()

	tests := []struct {
		name     string
		path     string
		wantCode int
	}{
		{name: "sciezka z prefiksem trafia w endpoint", path: "/api/test", wantCode: http.StatusNoContent},
		{name: "sciezka bez prefiksu daje 404", path: "/test", wantCode: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantCode, rec.Code)
		})
	}
}
