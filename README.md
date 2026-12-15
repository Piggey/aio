# aio

All-in-one REST API framework for Go. Write handlers as plain typed functions —
aio binds and validates the request, encodes the response, turns errors into
[RFC 9457](https://www.rfc-editor.org/rfc/rfc9457) Problem Details and generates
the OpenAPI document with an interactive UI straight from your Go types.

## Features

- **Typed handlers** – `func(ctx context.Context, in In) (Out, error)`; request and response are plain structs.
- **Request binding** – fields from `path`, `query`, `header` and `cookie` tags, body as JSON or XML (by `Content-Type`).
- **Validation** – `validate` tags via [go-playground/validator](https://github.com/go-playground/validator) (`aio.WithValidator`).
  The rules are also described in OpenAPI: `required`, `min`/`max`/`len`, `gt`/`gte`/`lt`/`lte` (value, length or items),
  `oneof` (`enum`), `dive` (array items), formats `email`, `uuid`, `url`/`uri`, `hostname`, `ipv4`, `ipv6` and `datetime`.
- **Content negotiation** – responses encoded as JSON or XML based on the `Accept` header.
- **Success status code by convention** – `201 Created` for `POST`, `204 No Content` (without a body) when `Out` is an empty struct
  such as `aio.Empty`, `200 OK` otherwise; the same status is described in OpenAPI.
- **Problem Details errors** – return `aio.Error(...)` (an `aio.HTTPError`) or one of the `aio.Err...` values; any other error becomes `500`.
  Unknown paths (`404`) and wrong methods (`405`) are answered the same way. `aio.WithDebug(true)` fills in `detail`.
- **Custom error body** – `aio.WithErrorMapper(func(ctx context.Context, err aio.HTTPError, debug bool) MyError {...})`
  replaces Problem Details with your own type, in the responses and in OpenAPI.
- **OpenAPI 3.2** – document generated from the endpoints and their types, served at `/openapi/json`,
  with a UI at `/openapi/ui` (Scalar by default, Swagger UI with `aio.WithUI(aio.OpenAPIUISwagger)`).
- **Security schemes** – API key, HTTP (Basic, Bearer), mutual TLS, OAuth2 and OpenID Connect, attached per endpoint with `aio.WithSecurity`.
- **Enums** – `aio.WithEnumType` documents a custom type as a list of allowed values.
- **Global prefix** – `aio.WithPrefix("/api")` serves every endpoint, including the ones in groups, under `/api`.
- **Groups and middlewares** – nested route groups, middlewares on the app, group or single endpoint;
  `middleware.Recover()`, `middleware.Logger()` and `middleware.Gzip()` included.
- **Standard handlers** – `GetStd`, `PostStd`, … accept `func(w http.ResponseWriter, r *http.Request) error` when you need full control.
- **No router dependency** – built on the standard `net/http.ServeMux`.

## Installation

```bash
go get github.com/Piggey/aio
```

Requires Go 1.27 or newer.

## Example

```go
package main

import (
	"context"
	"log"
	"net/http"

	"github.com/Piggey/aio"
	"github.com/Piggey/aio/middleware"
	"github.com/go-playground/validator/v10"
)

type (
	GetUserRequest struct {
		ID int `path:"id" validate:"gt=0"`
	}

	CreateUserRequest struct {
		Name string `json:"name" validate:"required"`
		Age  int    `json:"age" validate:"gte=0"`
	}

	User struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
)

func main() {
	app := aio.New("users api", "v1.0.0",
		aio.WithValidator(validator.New()),
		aio.WithOpenAPIOptions(
			aio.WithOpenAPIDescription("example users api"),
			aio.WithBearerSecurity("bearer", "JWT"),
		),
	)

	app.UseMiddleware(middleware.Recover(), middleware.Logger(nil))

	users := app.Group("/users")

	users.Get("/{id}", func(ctx context.Context, req GetUserRequest) (User, error) {
		if req.ID != 1 {
			return User{}, aio.ErrNotFound
		}

		return User{ID: 1, Name: "Jan", Age: 30}, nil
	}, aio.WithSummary("get user"), aio.WithErrorStatusCodes(http.StatusNotFound))

	users.Post("/", func(ctx context.Context, req CreateUserRequest) (User, error) {
		return User{ID: 2, Name: req.Name, Age: req.Age}, nil
	}, aio.WithSummary("create user"), aio.WithSecurity("bearer"))

	err := app.Run(":8080")
	if err != nil {
		log.Fatal(err)
	}
}
```

Then open <http://localhost:8080/openapi/ui>:

```bash
curl -i localhost:8080/users/2
```

```
HTTP/1.1 404 Not Found
Content-Type: application/json

{"title":"Not Found","status":404}
```

A larger example is in [examples/simple](examples/simple/simple.go).
