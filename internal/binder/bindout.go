package binder

import (
	"encoding"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"mime"
	"net/http"
	"reflect"
	"strconv"
)

// BindOut writes the header and cookie fields of obj as response headers and cookies,
// then writes statusCode and obj as the body: json by default, xml if requested with the Accept header.
// Header and cookie fields are a part of the body too, unless they are tagged with `json:"-"` and `xml:"-"`.
// Responses with 204 No Content have no body.
func (b *Binder) BindOut(w http.ResponseWriter, r *http.Request, statusCode int, obj any) error {
	err := bindOutParams(w, obj)
	if err != nil {
		return fmt.Errorf("bind params: %w", err)
	}

	if statusCode == http.StatusNoContent {
		w.WriteHeader(statusCode)
		return nil
	}

	accept := r.Header.Get("Accept")
	mimetype, _, err := mime.ParseMediaType(accept)
	if err != nil {
		mimetype = "*/*"
	}

	switch mimetype {
	case mimetypeApplicationXml:
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(statusCode)
		return xml.NewEncoder(w).Encode(obj)

	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		return json.NewEncoder(w).Encode(obj)
	}
}

// bindOutParams sets the response headers and cookies from the header and cookie fields of obj.
func bindOutParams(w http.ResponseWriter, obj any) error {
	v := reflect.ValueOf(obj)
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}

		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return nil
	}

	t := v.Type()
	for i := range v.NumField() {
		fv := v.Field(i)
		ft := t.Field(i)

		if !ft.IsExported() {
			continue
		}

		if header := ft.Tag.Get(TagHeader); header != "" {
			values, err := formatValues(fv)
			if err != nil {
				return fmt.Errorf("header: %s: %w", header, err)
			}

			for _, value := range values {
				w.Header().Add(header, value)
			}
		}

		if cookie := ft.Tag.Get(TagCookie); cookie != "" {
			err := setCookie(w, cookie, fv)
			if err != nil {
				return fmt.Errorf("cookie: %s: %w", cookie, err)
			}
		}
	}

	return nil
}

var cookieType = reflect.TypeFor[http.Cookie]()

// setCookie sets the cookie from a http.Cookie field (named name if it has no name) or from a field formatted as its value.
// Nil pointers and empty values set no cookie.
func setCookie(w http.ResponseWriter, name string, field reflect.Value) error {
	for field.Kind() == reflect.Pointer {
		if field.IsNil() {
			return nil
		}

		field = field.Elem()
	}

	if field.Type() == cookieType {
		cookie := field.Interface().(http.Cookie)
		if cookie.Name == "" {
			cookie.Name = name
		}

		http.SetCookie(w, &cookie)
		return nil
	}

	value, ok, err := formatValue(field)
	if err != nil || !ok {
		return err
	}

	http.SetCookie(w, &http.Cookie{Name: name, Value: value})
	return nil
}

// formatValues formats every element of a slice field, or the field itself.
func formatValues(field reflect.Value) ([]string, error) {
	if field.Kind() == reflect.Slice && field.Type() != reflect.TypeFor[[]byte]() {
		var values []string
		for i := range field.Len() {
			value, ok, err := formatValue(field.Index(i))
			if err != nil {
				return nil, err
			}

			if ok {
				values = append(values, value)
			}
		}

		return values, nil
	}

	value, ok, err := formatValue(field)
	if err != nil || !ok {
		return nil, err
	}

	return []string{value}, nil
}

var textMarshalerType = reflect.TypeFor[encoding.TextMarshaler]()

// formatValue formats a field the way setField parses it. ok is false for nil pointers and empty strings.
func formatValue(field reflect.Value) (value string, ok bool, err error) {
	for field.Kind() == reflect.Pointer {
		if field.IsNil() {
			return "", false, nil
		}

		field = field.Elem()
	}

	if field.Type().Implements(textMarshalerType) || reflect.PointerTo(field.Type()).Implements(textMarshalerType) {
		addressable := reflect.New(field.Type())
		addressable.Elem().Set(field)

		text, err := addressable.Interface().(encoding.TextMarshaler).MarshalText()
		if err != nil {
			return "", false, err
		}

		return string(text), len(text) != 0, nil
	}

	switch field.Kind() {
	case reflect.String:
		return field.String(), field.Len() != 0, nil
	case reflect.Int, reflect.Int64, reflect.Int32, reflect.Int16, reflect.Int8:
		return strconv.FormatInt(field.Int(), 10), true, nil
	case reflect.Uint, reflect.Uint64, reflect.Uint32, reflect.Uint16, reflect.Uint8:
		return strconv.FormatUint(field.Uint(), 10), true, nil
	case reflect.Bool:
		return strconv.FormatBool(field.Bool()), true, nil
	case reflect.Float64, reflect.Float32:
		return strconv.FormatFloat(field.Float(), 'g', -1, field.Type().Bits()), true, nil
	default:
		return "", false, fmt.Errorf("unsupported type: %s", field.Type())
	}
}
