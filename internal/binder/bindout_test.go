package binder

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type outBase struct {
	Base string `json:"base" xml:"base"`
}

type out struct {
	outBase
	XMLName  xml.Name     `json:"-" xml:"out"`
	ID       int          `json:"id" xml:"id"`
	Location string       `header:"Location" json:"-" xml:"-"`
	Total    *int         `header:"X-Total-Count" json:"-" xml:"-"`
	Links    []string     `header:"Link" json:"-" xml:"-"`
	Empty    string       `header:"X-Empty" json:"-" xml:"-"`
	Kept     string       `header:"X-Kept" json:"kept" xml:"kept"`
	Session  string       `cookie:"session" json:"-" xml:"-"`
	Theme    *http.Cookie `cookie:"theme" json:"-" xml:"-"`
	Expires  time.Time    `header:"X-Expires" json:"-" xml:"-"`
	private  string
}

func TestBindOut(t *testing.T) {
	total := 7
	obj := out{
		outBase:  outBase{Base: "b"},
		ID:       1,
		Location: "/items/1",
		Total:    &total,
		Links:    []string{"<a>", "<b>"},
		Kept:     "k",
		Session:  "abc",
		Theme:    &http.Cookie{Value: "dark", Path: "/", HttpOnly: true},
		Expires:  time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC),
	}

	tests := []struct {
		name     string
		accept   string
		status   int
		wantBody string
	}{
		{name: "json", accept: "", status: http.StatusCreated, wantBody: `{"base":"b","id":1,"kept":"k"}` + "\n"},
		{name: "xml", accept: "application/xml", status: http.StatusOK, wantBody: `<out><base>b</base><id>1</id><kept>k</kept></out>`},
		{name: "204 bez ciala", accept: "", status: http.StatusNoContent, wantBody: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Accept", tt.accept)

			err := New().BindOut(rec, req, tt.status, &obj)
			require.NoError(t, err)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.wantBody, rec.Body.String())
			assert.Equal(t, "/items/1", rec.Header().Get("Location"))
			assert.Equal(t, "7", rec.Header().Get("X-Total-Count"))
			assert.Equal(t, []string{"<a>", "<b>"}, rec.Header().Values("Link"))
			assert.Equal(t, "k", rec.Header().Get("X-Kept"))
			assert.Equal(t, "2026-12-15T10:00:00Z", rec.Header().Get("X-Expires"))
			assert.NotContains(t, rec.Header(), "X-Empty")
			assert.Equal(t, []string{"session=abc", "theme=dark; Path=/; HttpOnly"}, rec.Header().Values("Set-Cookie"))
		})
	}
}

func TestBindOut_BezNaglowkow(t *testing.T) {
	type plain struct {
		Name string `json:"name"`
	}

	rec := httptest.NewRecorder()
	err := New().BindOut(rec, httptest.NewRequest(http.MethodGet, "/", nil), http.StatusOK, plain{Name: "x"})

	require.NoError(t, err)
	assert.Equal(t, `{"name":"x"}`+"\n", rec.Body.String())
}

func TestBindOut_NieobslugiwanyTypNaglowka(t *testing.T) {
	type bad struct {
		Header struct{} `header:"X-Bad"`
	}

	rec := httptest.NewRecorder()
	err := New().BindOut(rec, httptest.NewRequest(http.MethodGet, "/", nil), http.StatusOK, bad{})

	assert.Error(t, err)
	assert.Empty(t, rec.Body.String())
}

func TestFormatValue(t *testing.T) {
	text := "x"

	tests := []struct {
		name   string
		value  any
		want   string
		wantOk bool
	}{
		{name: "string", value: "abc", want: "abc", wantOk: true},
		{name: "pusty string", value: "", want: "", wantOk: false},
		{name: "int", value: -3, want: "-3", wantOk: true},
		{name: "zero int", value: 0, want: "0", wantOk: true},
		{name: "uint", value: uint8(3), want: "3", wantOk: true},
		{name: "bool", value: true, want: "true", wantOk: true},
		{name: "float32", value: float32(1.5), want: "1.5", wantOk: true},
		{name: "wskaznik", value: &text, want: "x", wantOk: true},
		{name: "nil wskaznik", value: (*string)(nil), want: "", wantOk: false},
		{name: "TextMarshaler", value: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), want: "2026-01-02T03:04:05Z", wantOk: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok, err := formatValue(reflect.ValueOf(tt.value))
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.wantOk, ok)
		})
	}
}
