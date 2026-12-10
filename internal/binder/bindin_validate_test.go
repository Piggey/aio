package binder

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBindInValidatesBody(t *testing.T) {
	type in struct {
		Name string `json:"name" xml:"name" validate:"required"`
	}

	tests := []struct {
		name        string
		contentType string
		body        string
		wantErr     bool
	}{
		{name: "json z pustym wymaganym polem", contentType: "application/json", body: `{"name":""}`, wantErr: true},
		{name: "json poprawny", contentType: "application/json", body: `{"name":"x"}`},
		{name: "xml z pustym wymaganym polem", contentType: "application/xml", body: `<in><name></name></in>`, wantErr: true},
		{name: "xml poprawny", contentType: "application/xml", body: `<in><name>x</name></in>`},
		{name: "bez body tez waliduje", contentType: "application/json", body: ``, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/", strings.NewReader(tt.body))
			r.Header.Set("Content-Type", tt.contentType)

			var got in
			err := New().BindIn(r, &got)

			if tt.wantErr {
				assert.ErrorContains(t, err, "validation")
			} else {
				assert.NoError(t, err)
				assert.Equal(t, "x", got.Name)
			}
		})
	}
}
