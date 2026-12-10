package aio

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGroupTags(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) error { return nil }

	app := New("test", "1.0.0", WithOpenAPIOptions(WithOpenAPI(false)))
	app.GetStd("/health", handler)

	users := app.Group("/users")
	users.GetStd("/{id}", handler)
	users.PostStd("/", handler, WithTags("extra"))

	admins := users.Group("/admins/")
	admins.GetStd("/", handler)

	orders := app.Group("/orders")
	orders.UseEndpointOptions(WithTags("grupowy"))
	orders.GetStd("/", handler, WithTags("wlasny"))

	tests := []struct {
		name   string
		method string
		path   string
		want   []string
	}{
		{name: "endpoint aplikacji nie ma tagow", method: http.MethodGet, path: "/health", want: nil},
		{name: "endpoint grupy ma tag pelnej sciezki grupy", method: http.MethodGet, path: "/users/{id}", want: []string{"/users"}},
		{name: "WithTags endpointu nadpisuje tag grupy", method: http.MethodPost, path: "/users", want: []string{"extra"}},
		{name: "podgrupa ma tylko swoj tag z pelnej sciezki", method: http.MethodGet, path: "/users/admins", want: []string{"/users/admins"}},
		{name: "WithTags endpointu nadpisuje WithTags z opcji grupy", method: http.MethodGet, path: "/orders", want: []string{"wlasny"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			found := false
			for _, ep := range app.endpoints {
				if ep.method == tt.method && ep.path == tt.path {
					got = ep.tags
					found = true
				}
			}

			assert.True(t, found)
			assert.Equal(t, tt.want, got)
		})
	}
}
