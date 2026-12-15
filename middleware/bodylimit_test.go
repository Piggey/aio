package middleware

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Piggey/aio"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBodyLimit(t *testing.T) {
	tests := []struct {
		name          string
		body          string
		contentLength int64
		wantStatus    int
		wantNextCall  bool
	}{
		{name: "body ponizej limitu", body: "abc", contentLength: 3, wantStatus: 0, wantNextCall: true},
		{name: "body rowne limitowi", body: "abcde", contentLength: 5, wantStatus: 0, wantNextCall: true},
		{name: "Content-Length ponad limit", body: "abcdef", contentLength: 6, wantStatus: http.StatusRequestEntityTooLarge, wantNextCall: false},
		{name: "chunked ponad limit", body: "abcdef", contentLength: -1, wantStatus: http.StatusRequestEntityTooLarge, wantNextCall: true},
		{name: "chunked ponizej limitu", body: "abc", contentLength: -1, wantStatus: 0, wantNextCall: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nextCalled := false
			handler := BodyLimit(5)(func(w http.ResponseWriter, r *http.Request) error {
				nextCalled = true
				data, err := io.ReadAll(r.Body)
				if err != nil {
					// tak jak typowany handler: blad odczytu opakowany w 400
					return aio.Error(http.StatusBadRequest, "Bad Request", fmt.Errorf("read body: %w", err))
				}

				assert.Equal(t, tt.body, string(data))
				return nil
			})

			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			r.ContentLength = tt.contentLength

			err := handler(httptest.NewRecorder(), r)

			assert.Equal(t, tt.wantNextCall, nextCalled)
			if tt.wantStatus == 0 {
				assert.NoError(t, err)
				return
			}

			httpErr, ok := errors.AsType[aio.HTTPError](err)
			require.True(t, ok)
			assert.Equal(t, tt.wantStatus, httpErr.Status)

			maxBytesErr, ok := errors.AsType[*http.MaxBytesError](err)
			require.True(t, ok)
			assert.Equal(t, int64(5), maxBytesErr.Limit)
		})
	}
}

func TestBodyLimit_InneBledyBezZmian(t *testing.T) {
	want := aio.Error(http.StatusTeapot, "teapot", nil)
	handler := BodyLimit(5)(func(w http.ResponseWriter, r *http.Request) error {
		return want
	})

	err := handler(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/", strings.NewReader("abc")))

	assert.Equal(t, error(want), err)
}

func TestBodyLimit_BezBody(t *testing.T) {
	handler := BodyLimit(0)(func(w http.ResponseWriter, r *http.Request) error {
		assert.Equal(t, http.NoBody, r.Body)
		return nil
	})

	err := handler(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	assert.NoError(t, err)
}

func TestBodyLimit_UjemnyLimitPanikuje(t *testing.T) {
	assert.Panics(t, func() { BodyLimit(-1) })
}
