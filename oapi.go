package aio

import (
	"encoding"
	"encoding/json"
	"fmt"
	"html"
	"maps"
	"math/rand/v2"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/Piggey/aio/internal/binder"
	"github.com/Piggey/aio/internal/openapi"
)

type oapi struct {
	isEnabled  bool
	ui         OpenAPIUI
	uiPath     string
	schemaPath string
	openAPI    openapi.OpenAPI
	enums      map[reflect.Type][]any // registered with WithEnumType
	errorType  reflect.Type           // body of the error responses, set by WithErrorMapper
}

func defaultOAPI(name string, version string) oapi {
	return oapi{
		isEnabled:  true,
		ui:         OpenAPIUIScalar,
		uiPath:     "/openapi/ui",
		schemaPath: "/openapi/json",
		openAPI: openapi.OpenAPI{
			OpenAPI: openapi.OpenAPIVersion,
			Info: openapi.Info{
				Title:   name,
				Version: version,
			},
			Paths: map[string]openapi.PathItem{},
			Components: openapi.Components{
				Schemas: map[string]openapi.Schema{},
			},
		},
		enums: map[reflect.Type][]any{},
	}
}

func (o *oapi) addSecurityScheme(name string, scheme openapi.SecurityScheme, opts []securitySchemeOpt) {
	for _, opt := range opts {
		opt(&scheme)
	}

	if o.openAPI.Components.SecuritySchemes == nil {
		o.openAPI.Components.SecuritySchemes = map[string]openapi.SecurityScheme{}
	}

	o.openAPI.Components.SecuritySchemes[name] = scheme
}

// addErrorSchema registers the error type as a component schema,
// even if no endpoint declares error status codes with WithErrorStatusCodes.
func (o *oapi) addErrorSchema() {
	_ = o.schemaFor(o.errorType, "json")
}

// schemaHandler serves the OpenAPI document. It has to be created after all the endpoints are added.
func (o *oapi) schemaHandler() http.Handler {
	schema, err := json.Marshal(o.openAPI)
	if err != nil {
		panic(fmt.Sprintf("aio: json.Marshal openapi schema: %v", err))
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(schema)
	})
}

// uiHandler serves the selected UI pointing at schemaPath.
func (o *oapi) uiHandler() http.Handler {
	page := uiPage(o.ui, o.openAPI.Info.Title, o.schemaPath)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(page))
	})
}

func uiPage(ui OpenAPIUI, title string, schemaPath string) string {
	switch ui {
	case OpenAPIUIScalar:
		return scalarPage(title, schemaPath)
	case OpenAPIUISwagger:
		return swaggerPage(title, schemaPath)
	default:
		panic(fmt.Sprintf("aio: unsupported openapi ui: %q", ui))
	}
}

func swaggerPage(title string, schemaPath string) string {
	return fmt.Sprintf(`<!doctype html>
<html>
<head>
	<title>%s | Swagger UI</title>
	<meta charset="utf-8" />
	<meta name="viewport" content="width=device-width, initial-scale=1" />
	<link rel="icon" type="image/png" sizes="32x32" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist/favicon-32x32.png" />
	<link rel="icon" type="image/png" sizes="16x16" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist/favicon-16x16.png" />
	<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist/swagger-ui.css" />
</head>
<body>
	<div id="app"></div>
	<script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist/swagger-ui-bundle.js"></script>
	<script>SwaggerUIBundle({ url: %q, dom_id: '#app' })</script>
</body>
</html>`, html.EscapeString(title), schemaPath)
}

func scalarPage(title string, schemaPath string) string {
	return fmt.Sprintf(`<!doctype html>
<html>
<head>
	<title>%s | Scalar</title>
	<meta charset="utf-8" />
	<meta name="viewport" content="width=device-width, initial-scale=1" />
	<link rel="icon" type="image/svg+xml" href="https://scalar.com/favicon.svg" />
</head>
<body>
	<div id="app"></div>
	<script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
	<script>Scalar.createApiReference('#app', { url: %q })</script>
</body>
</html>`, html.EscapeString(title), schemaPath)
}

func (o *oapi) addEndpoint(ep Endpoint) {
	undefined := checkSecuritySchemes(ep.security, o.openAPI.Components.SecuritySchemes)
	if len(undefined) > 0 {
		panic(fmt.Sprintf("aio: %s %s: undefined security schemes: %s", ep.method, ep.path, strings.Join(undefined, ", ")))
	}

	pathItem := o.openAPI.Paths[ep.path] // other methods may already be registered under the same path
	operation := o.newOperation(ep)
	o.openAPI.Paths[ep.path] = withOperation(pathItem, ep.method, operation)
}

func (o *oapi) newOperation(ep Endpoint) openapi.Operation {
	parameters, requestBody := o.parseInType(ep.inType)

	return openapi.Operation{
		OperationID: newOperationID(ep.method, ep.path),
		Summary:     ep.summary,
		Description: ep.description,
		Tags:        ep.tags,
		Parameters:  parameters,
		RequestBody: requestBody,
		Responses:   o.parseOutType(ep.outType, ep.successStatusCode, ep.errorStatusCodes),
		Deprecated:  ep.deprecated,
		Security:    ep.security,
	}
}

func checkSecuritySchemes(security []map[string][]string, schemes map[string]openapi.SecurityScheme) []string {
	undefined := []string{}
	for _, requirement := range security {
		for name := range requirement {
			_, ok := schemes[name]
			if !ok && !slices.Contains(undefined, name) {
				undefined = append(undefined, name)
			}
		}
	}

	slices.Sort(undefined)
	return undefined
}

func withOperation(pathItem openapi.PathItem, method string, operation openapi.Operation) openapi.PathItem {
	switch method {
	case http.MethodGet:
		pathItem.Get = &operation
	case http.MethodPut:
		pathItem.Put = &operation
	case http.MethodPost:
		pathItem.Post = &operation
	case http.MethodDelete:
		pathItem.Delete = &operation
	case http.MethodOptions:
		pathItem.Options = &operation
	case http.MethodHead:
		pathItem.Head = &operation
	case http.MethodPatch:
		pathItem.Patch = &operation
	case http.MethodTrace:
		pathItem.Trace = &operation
	case "QUERY":
		pathItem.Query = &operation
	default:
		// the map is shared with the caller's copy, so it has to be cloned before writing
		additionalOperations := maps.Clone(pathItem.AdditionalOperations)
		if additionalOperations == nil {
			additionalOperations = map[string]openapi.Operation{}
		}
		additionalOperations[method] = operation
		pathItem.AdditionalOperations = additionalOperations
	}

	return pathItem
}

func newOperationID(method, path string) string {
	return fmt.Sprintf("%s%s", method, strings.ReplaceAll(path, "/", "-"))
}

func (o *oapi) parseOutType(outType reflect.Type, successStatusCode int, errorStatusCodes []int) map[int]openapi.Response {
	responses := map[int]openapi.Response{
		successStatusCode: o.newResponse(successStatusCode, outType),
	}

	for _, statusCode := range errorStatusCodes {
		responses[statusCode] = o.newResponse(statusCode, o.errorType)
	}

	return responses
}

// newResponse describes a response the way binder.BindOut writes it: header and cookie fields as headers,
// the rest as the body - json by default, xml if requested with the Accept header. Both share the json schema.
func (o *oapi) newResponse(statusCode int, t reflect.Type) openapi.Response {
	t, _ = derefType(t)

	response := openapi.Response{
		Description: http.StatusText(statusCode),
		Headers:     o.responseHeaders(t),
	}

	if !hasResponseBody(t) {
		return response // nothing worth describing
	}

	schema := o.schemaFor(t, "json")
	response.Content = map[string]openapi.MediaType{
		"application/json": {Schema: schema},
		"application/xml":  {Schema: schema},
	}

	return response
}

// responseHeaders describes the header fields of the struct and its cookie fields as the Set-Cookie header.
func (o *oapi) responseHeaders(t reflect.Type) map[string]openapi.Header {
	if t.Kind() != reflect.Struct {
		return nil
	}

	headers := map[string]openapi.Header{}
	var cookies []string
	cookiesRequired := false

	for field := range t.Fields() {
		if !field.IsExported() {
			continue
		}

		if name := field.Tag.Get(binder.TagHeader); name != "" {
			baseSchema := o.schemaFor(field.Type, "")
			schema := withValidateRules(baseSchema, field.Tag.Get("validate"))
			headers[name] = openapi.Header{
				Schema:   &schema,
				Required: isRequired(field),
			}
		}

		if name := field.Tag.Get(binder.TagCookie); name != "" {
			cookies = append(cookies, name)
			cookiesRequired = cookiesRequired || isRequired(field)
		}
	}

	if len(cookies) > 0 {
		headers["Set-Cookie"] = openapi.Header{
			Description: "Cookies: " + strings.Join(cookies, ", "),
			Schema:      &openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString},
			Required:    cookiesRequired,
		}
	}

	if len(headers) == 0 {
		return nil
	}

	return headers
}

// hasResponseBody reports whether binder.BindOut writes a body for the type:
// a struct needs a field outside of headers and cookies, unless it encodes itself.
func hasResponseBody(t reflect.Type) bool {
	t, _ = derefType(t)
	if t.Kind() != reflect.Struct || reflect.PointerTo(t).Implements(reflect.TypeFor[json.Marshaler]()) {
		return true
	}

	has, _ := hasBody(t, "json")
	return has
}

func (o *oapi) parseInType(inType reflect.Type) (parameters []openapi.Param, reqBody *openapi.RequestBody) {
	if inType == nil {
		return nil, nil
	}

	inType, _ = derefType(inType)
	if inType.Kind() != reflect.Struct {
		return nil, nil
	}

	return o.parseParams(inType), o.parseRequestBody(inType)
}

func (o *oapi) parseParams(t reflect.Type) []openapi.Param {
	var parameters []openapi.Param

	for field := range t.Fields() {
		if !field.IsExported() {
			continue // skip private fields
		}

		parameters = append(parameters, o.fieldParams(field)...)
	}

	return parameters
}

// fieldParams returns a parameter for every parameter tag of the field.
func (o *oapi) fieldParams(field reflect.StructField) []openapi.Param {
	var parameters []openapi.Param

	if name := field.Tag.Get(binder.TagHeader); name != "" {
		parameters = append(parameters, o.newParam(field, name, openapi.ParameterLocationHeader))
	}

	if name := field.Tag.Get(binder.TagQuery); name != "" {
		parameters = append(parameters, o.newParam(field, name, openapi.ParameterLocationQuery))
	}

	if name := field.Tag.Get(binder.TagPath); name != "" {
		parameters = append(parameters, o.newParam(field, name, openapi.ParameterLocationPath))
	}

	if name := field.Tag.Get(binder.TagCookie); name != "" {
		parameters = append(parameters, o.newParam(field, name, openapi.ParameterLocationCookie))
	}

	return parameters
}

func (o *oapi) newParam(field reflect.StructField, name string, location openapi.ParameterLocation) openapi.Param {
	baseSchema := o.schemaFor(field.Type, "")
	schema := withValidateRules(baseSchema, field.Tag.Get("validate"))

	return openapi.Param{
		Name:     name,
		In:       location,
		Schema:   &schema,
		Required: location == openapi.ParameterLocationPath || isRequired(field),
	}
}

// parseRequestBody describes the body the way binder.BindIn reads it: json or xml, both share the json schema.
func (o *oapi) parseRequestBody(t reflect.Type) *openapi.RequestBody {
	has, required := hasBody(t, "json")
	if !has {
		return nil
	}

	schema := o.structSchemaFor(t, "json")

	return &openapi.RequestBody{
		Content: map[string]openapi.MediaType{
			"application/json": {Schema: schema},
			"application/xml":  {Schema: schema},
		},
		Required: required,
	}
}

// hasBody reports whether any field of the struct is a part of the body encoded with bodyTag
// and whether any of those fields is required.
func hasBody(t reflect.Type, bodyTag string) (has bool, required bool) {
	for field := range t.Fields() {
		if !field.IsExported() {
			continue
		}

		if _, ok := bodyFieldName(field, bodyTag); !ok {
			continue
		}

		has = true
		required = required || isRequired(field)
	}

	return has, required
}

// structSchemaFor registers the struct as a component schema and returns a reference to it.
func (o *oapi) structSchemaFor(t reflect.Type, bodyTag string) openapi.SchemaSimpleOrRef {
	name := schemaName(t)
	ref := openapi.SchemaSimpleOrRef{Ref: "#/components/schemas/" + name}

	if _, exists := o.openAPI.Components.Schemas[name]; exists {
		return ref
	}

	o.openAPI.Components.Schemas[name] = openapi.Schema{} // placeholder against recursive types
	o.openAPI.Components.Schemas[name] = o.objectSchema(t, bodyTag)

	return ref
}

func (o *oapi) objectSchema(t reflect.Type, bodyTag string) openapi.Schema {
	schema := openapi.Schema{
		Type:       openapi.DataTypeObject,
		Properties: map[string]openapi.SchemaSimpleOrRef{},
	}

	for field := range t.Fields() {
		if !field.IsExported() {
			continue
		}

		propName, ok := bodyFieldName(field, bodyTag)
		if !ok {
			continue
		}

		propSchema := o.schemaFor(field.Type, bodyTag)
		schema.Properties[propName] = withValidateRules(propSchema, field.Tag.Get("validate"))
		if isRequired(field) {
			schema.Required = append(schema.Required, propName)
		}
	}

	return schema
}

func (o *oapi) schemaFor(t reflect.Type, bodyTag string) openapi.SchemaSimpleOrRef {
	t, nullable := derefType(t)

	// user defined overrides are called on a pointer to zero value,
	// since its method set includes value receiver methods too
	zero := reflect.New(t).Interface()

	var schema openapi.SchemaSimpleOrRef
	if typer, ok := zero.(OpenAPITyper); ok {
		schema.Type = openapi.DataType(typer.OpenAPIType())
	} else {
		schema = o.baseSchemaFor(t, bodyTag)
	}

	if formatter, ok := zero.(OpenAPIFormatter); ok && schema.Ref == "" {
		schema.Format = openapi.DataFormat(formatter.OpenAPIFormat())
	}

	if values, ok := o.enums[t]; ok {
		schema = o.enumSchemaFor(t, schema, values)
	}

	schema.Nullable = nullable
	return schema
}

// enumSchemaFor registers the enum type as a component schema and returns a reference to it.
// base describes the underlying type of the enum.
func (o *oapi) enumSchemaFor(t reflect.Type, base openapi.SchemaSimpleOrRef, values []any) openapi.SchemaSimpleOrRef {
	name := schemaName(t)
	ref := openapi.SchemaSimpleOrRef{Ref: "#/components/schemas/" + name}

	if _, exists := o.openAPI.Components.Schemas[name]; exists {
		return ref
	}

	o.openAPI.Components.Schemas[name] = openapi.Schema{
		Type:   base.Type,
		Format: base.Format,
		Enum:   values,
	}

	return ref
}

// baseSchemaFor builds a schema for a non-pointer type, without user defined overrides.
func (o *oapi) baseSchemaFor(t reflect.Type, bodyTag string) openapi.SchemaSimpleOrRef {
	if schema, ok := wellKnownSchema(t); ok {
		return schema
	}

	if schema, ok := primitiveSchema(t.Kind()); ok {
		return schema
	}

	switch t.Kind() {
	case reflect.Slice, reflect.Array:
		items := o.schemaFor(t.Elem(), bodyTag)
		return openapi.SchemaSimpleOrRef{Type: openapi.DataTypeArray, Items: &items}
	case reflect.Map:
		values := o.schemaFor(t.Elem(), bodyTag)
		return openapi.SchemaSimpleOrRef{Type: openapi.DataTypeObject, AdditionalProperties: &values}
	case reflect.Struct:
		return o.structSchemaFor(t, bodyTag)
	default:
		// interfaces, funcs, channels etc. can't be described, leave the schema empty (any type)
		return openapi.SchemaSimpleOrRef{}
	}
}

// wellKnownSchema describes types with a custom text representation.
func wellKnownSchema(t reflect.Type) (openapi.SchemaSimpleOrRef, bool) {
	switch t {
	case reflect.TypeFor[time.Time]():
		return openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Format: openapi.DataFormatDateTime}, true
	case reflect.TypeFor[[]byte]():
		return openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Format: openapi.DataFormatByte}, true
	}

	// popular third party types, recognized by name to avoid importing them
	switch t.PkgPath() + "." + t.Name() {
	case "github.com/google/uuid.UUID",
		"github.com/gofrs/uuid.UUID",
		"github.com/gofrs/uuid/v5.UUID",
		"github.com/satori/go.uuid.UUID":
		return openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Format: openapi.DataFormatUUID}, true
	case "cloud.google.com/go/civil.Date":
		return openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Format: openapi.DataFormatDate}, true
	case "github.com/shopspring/decimal.Decimal":
		return openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString, Format: openapi.DataFormatDecimal}, true
	}

	if reflect.PointerTo(t).Implements(reflect.TypeFor[encoding.TextMarshaler]()) {
		return openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString}, true
	}

	return openapi.SchemaSimpleOrRef{}, false
}

func primitiveSchema(kind reflect.Kind) (openapi.SchemaSimpleOrRef, bool) {
	switch kind {
	case reflect.String:
		return openapi.SchemaSimpleOrRef{Type: openapi.DataTypeString}, true
	case reflect.Bool:
		return openapi.SchemaSimpleOrRef{Type: openapi.DataTypeBoolean}, true
	case reflect.Int8, reflect.Int16, reflect.Int32, reflect.Uint8, reflect.Uint16:
		return openapi.SchemaSimpleOrRef{Type: openapi.DataTypeInteger, Format: openapi.DataFormatInt32}, true
	case reflect.Int, reflect.Int64, reflect.Uint, reflect.Uint32, reflect.Uint64:
		return openapi.SchemaSimpleOrRef{Type: openapi.DataTypeInteger, Format: openapi.DataFormatInt64}, true
	case reflect.Float32:
		return openapi.SchemaSimpleOrRef{Type: openapi.DataTypeNumber, Format: openapi.DataFormatFloat}, true
	case reflect.Float64:
		return openapi.SchemaSimpleOrRef{Type: openapi.DataTypeNumber, Format: openapi.DataFormatDouble}, true
	default:
		return openapi.SchemaSimpleOrRef{}, false
	}
}

func schemaName(t reflect.Type) string {
	if t.Name() == "" {
		return fmt.Sprintf("Anonymous%08x", rand.Uint32())
	}

	return sanitizeSchemaName(t.String())
}

// sanitizeSchemaName replaces characters not allowed in component names with `_`.
// Package qualified names (e.g. civil.Date) stay untouched, generic types
// (e.g. pkg.Page[github.com/x/y.User]) are affected.
func sanitizeSchemaName(name string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			return r
		default:
			return '_'
		}
	}, name)
}

func bodyFieldName(field reflect.StructField, bodyTag string) (string, bool) {
	if bodyTag == "" {
		return field.Name, true
	}

	value := field.Tag.Get(bodyTag)
	if value == "-" {
		return "", false
	}

	if value == "" && hasParamTag(field) {
		return "", false // endpoint parameter, not a part of the body
	}

	name, _, _ := strings.Cut(value, ",")
	if name == "" {
		return field.Name, true
	}

	return name, true
}

func hasParamTag(field reflect.StructField) bool {
	return field.Tag.Get(binder.TagHeader) != "" ||
		field.Tag.Get(binder.TagQuery) != "" ||
		field.Tag.Get(binder.TagPath) != "" ||
		field.Tag.Get(binder.TagCookie) != ""
}

func isRequired(field reflect.StructField) bool {
	for rule := range strings.SplitSeq(field.Tag.Get("validate"), ",") {
		if rule == "required" {
			return true
		}
	}

	return false
}

// derefType strips pointers from the type. The second return value is true if there were any.
func derefType(t reflect.Type) (reflect.Type, bool) {
	nullable := false
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
		nullable = true
	}

	return t, nullable
}
