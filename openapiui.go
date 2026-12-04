package aio

// OpenAPIUI is the UI serving the OpenAPI document under the UI path.
type OpenAPIUI string

const (
	OpenAPIUIScalar  OpenAPIUI = "scalar"
	OpenAPIUISwagger OpenAPIUI = "swagger"
)
