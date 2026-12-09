package middleware

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAcceptsGzip(t *testing.T) {
	tests := []struct {
		name            string
		acceptEncodings []string
		want            bool
	}{
		{name: "brak naglowka", acceptEncodings: nil, want: false},
		{name: "gzip", acceptEncodings: []string{"gzip"}, want: true},
		{name: "gzip wielkimi literami", acceptEncodings: []string{"GZIP"}, want: true},
		{name: "x-gzip", acceptEncodings: []string{"x-gzip"}, want: true},
		{name: "gzip na liscie", acceptEncodings: []string{"deflate, gzip;q=0.8, br"}, want: true},
		{name: "gzip w kolejnym naglowku", acceptEncodings: []string{"br", "gzip"}, want: true},
		{name: "tylko inne kodowania", acceptEncodings: []string{"deflate, br"}, want: false},
		{name: "gzip z q=0 jest odrzucony", acceptEncodings: []string{"gzip;q=0"}, want: false},
		{name: "gwiazdka akceptuje gzip", acceptEncodings: []string{"*"}, want: true},
		{name: "jawny gzip q=0 wygrywa z gwiazdka", acceptEncodings: []string{"gzip;q=0, *"}, want: false},
		{name: "gwiazdka z q=0", acceptEncodings: []string{"*;q=0"}, want: false},
		{name: "niepoprawne q jest traktowane jak 0", acceptEncodings: []string{"gzip;q=abc"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, acceptsGzip(tt.acceptEncodings))
		})
	}
}

func TestGzipOdpowiedz(t *testing.T) {
	const body = `{"message":"hello hello hello hello"}`

	tests := []struct {
		name           string
		acceptEncoding string
		status         int
		write          bool
		wantGzip       bool
	}{
		{name: "klient akceptuje gzip", acceptEncoding: "gzip", status: http.StatusOK, write: true, wantGzip: true},
		{name: "klient nie akceptuje gzip", acceptEncoding: "", status: http.StatusOK, write: true, wantGzip: false},
		{name: "204 nie jest kompresowane", acceptEncoding: "gzip", status: http.StatusNoContent, write: false, wantGzip: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := Gzip(gzip.DefaultCompression)(func(w http.ResponseWriter, r *http.Request) error {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				if tt.write {
					_, err := w.Write([]byte(body))
					return err
				}
				return nil
			})

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.acceptEncoding != "" {
				req.Header.Set("Accept-Encoding", tt.acceptEncoding)
			}
			rec := httptest.NewRecorder()

			err := handler(rec, req)

			assert.NoError(t, err)
			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, "Accept-Encoding", rec.Header().Get("Vary"))

			if !tt.wantGzip {
				assert.Empty(t, rec.Header().Get("Content-Encoding"))
				if tt.write {
					assert.Equal(t, body, rec.Body.String())
				}
				return
			}

			assert.Equal(t, "gzip", rec.Header().Get("Content-Encoding"))
			gzr, err := gzip.NewReader(rec.Body)
			assert.NoError(t, err)
			got, err := io.ReadAll(gzr)
			assert.NoError(t, err)
			assert.Equal(t, body, string(got))
		})
	}
}

func TestGzipZadanie(t *testing.T) {
	const body = `{"name":"test"}`

	var compressed bytes.Buffer
	gzw := gzip.NewWriter(&compressed)
	_, _ = gzw.Write([]byte(body))
	_ = gzw.Close()

	tests := []struct {
		name            string
		contentEncoding string
		body            []byte
		wantBody        string
		wantErr         bool
	}{
		{name: "skompresowane cialo jest rozpakowywane", contentEncoding: "gzip", body: compressed.Bytes(), wantBody: body},
		{name: "nieskompresowane cialo jest bez zmian", contentEncoding: "", body: []byte(body), wantBody: body},
		{name: "niepoprawny gzip daje blad", contentEncoding: "gzip", body: []byte(body), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotBody []byte
			var gotEncoding string
			handler := Gzip(gzip.DefaultCompression)(func(w http.ResponseWriter, r *http.Request) error {
				gotEncoding = r.Header.Get("Content-Encoding")
				var err error
				gotBody, err = io.ReadAll(r.Body)
				return err
			})

			req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(tt.body))
			if tt.contentEncoding != "" {
				req.Header.Set("Content-Encoding", tt.contentEncoding)
			}

			err := handler(httptest.NewRecorder(), req)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tt.wantBody, string(gotBody))
			assert.Empty(t, gotEncoding)
		})
	}
}

func TestGzipNiepoprawnyPoziom(t *testing.T) {
	assert.Panics(t, func() { Gzip(42) })
}
