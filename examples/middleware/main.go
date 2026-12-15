package main

import (
	"compress/gzip"
	"context"
	"crypto/rand"
	"log"
	"log/slog"
	"net/http"

	"github.com/Piggey/aio"
	"github.com/Piggey/aio/middleware"
)

type (
	HelloRequest struct {
		Name string `query:"name" validate:"required" json:"-" xml:"-"`
	}

	HelloResponse struct {
		Message   string `json:"message"`
		RequestID string `json:"requestId,omitempty"`
	}

	EchoRequest struct {
		Text string `json:"text"`
	}

	EchoResponse struct {
		Text string `json:"text"`
	}
)

type requestIDKey struct{}

// RequestID to wlasny middleware: nadaje kazdemu requestowi identyfikator,
// ustawia go w naglowku odpowiedzi i przekazuje dalej przez kontekst.
func RequestID() aio.Middleware {
	return func(next aio.HandlerFunc) aio.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			id := r.Header.Get("X-Request-Id")
			if id == "" {
				id = rand.Text()
			}

			w.Header().Set("X-Request-Id", id)
			ctx := context.WithValue(r.Context(), requestIDKey{}, id)
			return next(w, r.WithContext(ctx))
		}
	}
}

// APIKey to wlasny middleware uzywany tylko na wybranym endpoincie (aio.WithMiddlewares).
func APIKey(key string) aio.Middleware {
	return func(next aio.HandlerFunc) aio.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			if r.Header.Get("X-Api-Key") != key {
				return aio.ErrUnauthorized
			}

			return next(w, r)
		}
	}
}

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)

	app := aio.New(
		"middleware example", "v1.0.0",
		aio.WithDebug(true),
		aio.WithOpenAPIOptions(aio.WithAPIKeySecurity("apiKey", "X-Api-Key", aio.ParameterLocationHeader)),
	)

	app.UseMiddleware(
		middleware.Logger(nil),
		middleware.Recover(),
		middleware.Gzip(gzip.DefaultCompression),
		middleware.BodyLimit(1024),
		RequestID(),
	)

	app.Get("/hello", func(ctx context.Context, req HelloRequest) (HelloResponse, error) {
		id, _ := ctx.Value(requestIDKey{}).(string)
		return HelloResponse{
			Message:   "czesc, " + req.Name,
			RequestID: id,
		}, nil
	})

	app.Post("/echo", func(ctx context.Context, req EchoRequest) (EchoResponse, error) {
		return EchoResponse{Text: req.Text}, nil
	}, aio.WithErrorStatusCodes(http.StatusRequestEntityTooLarge))

	app.Get("/panic", func(ctx context.Context, _ aio.Empty) (aio.Empty, error) {
		panic("cos poszlo bardzo nie tak")
	})

	app.Get("/secret", func(ctx context.Context, _ aio.Empty) (HelloResponse, error) {
		return HelloResponse{Message: "tajemnica"}, nil
	},
		aio.WithMiddlewares(APIKey("tajne")),
		aio.WithSecurity("apiKey"),
		aio.WithErrorStatusCodes(http.StatusUnauthorized),
	)

	err := app.Run(":8080")
	if err != nil {
		log.Fatalf("app.Run: %v", err)
	}
}
