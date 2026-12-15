package aio

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Piggey/aio/internal/openapi"
	"github.com/stretchr/testify/assert"
)

func TestWithValidateRules(t *testing.T) {
	integer := openapi.SchemaSimpleOrRef{Type: openapi.DataTypeInteger, Format: openapi.DataFormatInt64}
	number := openapi.SchemaSimpleOrRef{Type: openapi.DataTypeNumber, Format: openapi.DataFormatDouble}
	str := openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString}
	strings := openapi.SchemaSimpleOrRef{Type: openapi.DataTypeArray, Items: &str}

	tests := []struct {
		name   string
		schema openapi.SchemaSimpleOrRef
		tag    string
		want   openapi.SchemaSimpleOrRef
	}{
		{
			name:   "pusty tag nie zmienia schematu",
			schema: integer,
			tag:    "",
			want:   integer,
		},
		{
			name:   "gte i lte na liczbie daja minimum i maximum",
			schema: integer,
			tag:    "gte=0,lte=10",
			want:   openapi.SchemaSimpleOrRef{Type: openapi.DataTypeInteger, Format: openapi.DataFormatInt64, Minimum: new(0.0), Maximum: new(10.0)},
		},
		{
			name:   "min i max na liczbie daja minimum i maximum",
			schema: number,
			tag:    "min=0.5,max=1.5",
			want:   openapi.SchemaSimpleOrRef{Type: openapi.DataTypeNumber, Format: openapi.DataFormatDouble, Minimum: new(0.5), Maximum: new(1.5)},
		},
		{
			name:   "gt i lt na liczbie daja granice wylaczne",
			schema: integer,
			tag:    "gt=0,lt=100",
			want:   openapi.SchemaSimpleOrRef{Type: openapi.DataTypeInteger, Format: openapi.DataFormatInt64, ExclusiveMinimum: new(0.0), ExclusiveMaximum: new(100.0)},
		},
		{
			name:   "min i max na stringu daja dlugosc",
			schema: str,
			tag:    "required,min=3,max=50",
			want:   openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, MinLength: new(3), MaxLength: new(50)},
		},
		{
			name:   "gt i lt na stringu przesuwaja dlugosc o jeden",
			schema: str,
			tag:    "gt=3,lt=10",
			want:   openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, MinLength: new(4), MaxLength: new(9)},
		},
		{
			name:   "len na stringu daje rowna minimalna i maksymalna dlugosc",
			schema: str,
			tag:    "len=2",
			want:   openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, MinLength: new(2), MaxLength: new(2)},
		},
		{
			name:   "min i max na slice daja liczbe elementow",
			schema: strings,
			tag:    "min=1,max=5",
			want:   openapi.SchemaSimpleOrRef{Type: openapi.DataTypeArray, Items: &str, MinItems: new(1), MaxItems: new(5)},
		},
		{
			name:   "reguly po dive dotycza elementow",
			schema: strings,
			tag:    "min=1,dive,max=10,email",
			want: openapi.SchemaSimpleOrRef{
				Type:     openapi.DataTypeArray,
				Items:    &openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Format: openapi.DataFormatEmail, MaxLength: new(10)},
				MinItems: new(1),
			},
		},
		{
			name:   "oneof na stringu daje enum, takze z wartosciami w apostrofach",
			schema: str,
			tag:    "oneof=red green 'light blue'",
			want:   openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Enum: []any{"red", "green", "light blue"}},
		},
		{
			name:   "oneof na liczbie daje enum liczb",
			schema: integer,
			tag:    "oneof=1 2 3",
			want:   openapi.SchemaSimpleOrRef{Type: openapi.DataTypeInteger, Format: openapi.DataFormatInt64, Enum: []any{int64(1), int64(2), int64(3)}},
		},
		{
			name:   "oneof z niepoprawna liczba jest pomijany",
			schema: integer,
			tag:    "oneof=1 abc",
			want:   integer,
		},
		{
			name:   "format jest ustawiany na stringu",
			schema: str,
			tag:    "uuid4",
			want:   openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Format: openapi.DataFormatUUID},
		},
		{
			name:   "format i dlugosc lacza sie",
			schema: str,
			tag:    "email,max=100",
			want:   openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Format: openapi.DataFormatEmail, MaxLength: new(100)},
		},
		{
			name:   "istniejacy format nie jest nadpisywany",
			schema: openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Format: openapi.DataFormatDateTime},
			tag:    "email",
			want:   openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Format: openapi.DataFormatDateTime},
		},
		{
			name:   "datetime z data daje format date",
			schema: str,
			tag:    "datetime=2006-01-02",
			want:   openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Format: openapi.DataFormatDate},
		},
		{
			name:   "datetime z nieznanym layoutem jest pomijany",
			schema: str,
			tag:    "datetime=02.01.2006",
			want:   str,
		},
		{
			name:   "format na liczbie jest pomijany",
			schema: integer,
			tag:    "email",
			want:   integer,
		},
		{
			name:   "dlugosc na []byte jest pomijana",
			schema: openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Format: openapi.DataFormatByte},
			tag:    "max=10",
			want:   openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Format: openapi.DataFormatByte},
		},
		{
			name:   "gt bez parametru jest pomijany",
			schema: openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Format: openapi.DataFormatDateTime},
			tag:    "gt",
			want:   openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Format: openapi.DataFormatDateTime},
		},
		{
			name:   "referencja nie jest zmieniana",
			schema: openapi.SchemaSimpleOrRef{Ref: "#/components/schemas/aio.item"},
			tag:    "min=1",
			want:   openapi.SchemaSimpleOrRef{Ref: "#/components/schemas/aio.item"},
		},
		{
			name:   "nieznane reguly sa pomijane",
			schema: str,
			tag:    "omitempty,alphanum,required_if=Field 1",
			want:   str,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, withValidateRules(tt.schema, tt.tag))
		})
	}
}

func TestWithValidateRules_NieZmieniaWejscia(t *testing.T) {
	str := openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString}
	schema := openapi.SchemaSimpleOrRef{Type: openapi.DataTypeArray, Items: &str}

	_ = withValidateRules(schema, "dive,max=10")

	assert.Equal(t, openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString}, str)
}

func TestWithValidateRules_JSON(t *testing.T) {
	schema := withValidateRules(openapi.SchemaSimpleOrRef{Type: openapi.DataTypeInteger}, "gte=0")

	got, err := json.Marshal(schema)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"type":"integer","minimum":0}`, string(got))
}

func TestValidateRulesWSchemacie(t *testing.T) {
	type request struct {
		ID    int      `path:"id" validate:"gt=0"`
		Limit int      `query:"limit" validate:"min=1,max=100"`
		Name  string   `json:"name" validate:"required,min=3,max=50"`
		Tags  []string `json:"tags" validate:"max=5,dive,oneof=a b"`
	}

	o := newTestOAPI()
	params, _ := o.parseInType(reflect.TypeFor[request]())

	assert.Equal(t, openapi.SchemaSimpleOrRef{Type: openapi.DataTypeInteger, Format: openapi.DataFormatInt64, ExclusiveMinimum: new(0.0)}, *params[0].Schema)
	assert.Equal(t, openapi.SchemaSimpleOrRef{Type: openapi.DataTypeInteger, Format: openapi.DataFormatInt64, Minimum: new(1.0), Maximum: new(100.0)}, *params[1].Schema)

	body := o.openAPI.Components.Schemas["aio.request"]
	assert.Equal(t, []string{"name"}, body.Required)
	assert.Equal(t, openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, MinLength: new(3), MaxLength: new(50)}, body.Properties["name"])
	assert.Equal(t, openapi.SchemaSimpleOrRef{
		Type:     openapi.DataTypeArray,
		Items:    &openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Enum: []any{"a", "b"}},
		MaxItems: new(5),
	}, body.Properties["tags"])
}
