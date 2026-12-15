package main

import (
	"compress/gzip"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"

	"github.com/Piggey/aio"
	"github.com/Piggey/aio/middleware"
)

type MojWlasnyBlad struct {
	Tytul    string       `json:"tytul"`
	KodBledu MyCustomEnum `json:"kodBledu"`
	Stringi  []string     `json:"stringi"`
}

type MyCustomEnum string

const (
	MyCustomEnumFirst  MyCustomEnum = "first"
	MyCustomEnumSecond MyCustomEnum = "second"
	MyCustomEnumThird  MyCustomEnum = "third"
)

var MyCustomEnumValues = []MyCustomEnum{MyCustomEnumFirst, MyCustomEnumSecond, MyCustomEnumThird}

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)

	app := aio.New(
		"my cool api", "v1.0.0",
		aio.WithOpenAPIOptions(
			aio.WithAPIKeySecurity("apiKey", "api_key", aio.ParameterLocationQuery),
			aio.WithEnumType(MyCustomEnumValues),
			aio.WithOpenAPI(true),
		),
		aio.WithDebug(true),
		aio.WithErrorMapper(func(ctx context.Context, httperr aio.HTTPError, debug bool) MojWlasnyBlad {
			kod := MyCustomEnumFirst
			if errors.Is(httperr.Err, sql.ErrNoRows) {
				kod = MyCustomEnumSecond
			}

			mwb := MojWlasnyBlad{
				Tytul:    httperr.Title,
				KodBledu: kod,
			}

			if debug {
				mwb.Stringi = append(mwb.Stringi, "dibag")
			}

			return mwb
		}),
	)

	app.UseMiddleware(middleware.Recover(), middleware.Logger(nil), middleware.Gzip(gzip.DefaultCompression))

	app.Get("/test/{id}", func(ctx context.Context, req TestParamRequest) (struct{}, error) {
		log.Println("test")
		return struct{}{}, nil
	})

	app.Post("/test", func(ctx context.Context, req TestRequest) (TestResponse, error) {
		if req.Age < 18 {
			return TestResponse{}, fmt.Errorf("chyba cie pojebalo")
		}

		return TestResponse{
			Success: true,
		}, nil
	}, aio.WithSecurity("apiKey"), aio.WithSuccessStatusCode(http.StatusCreated))

	kutas := app.Group("/kutas")

	kutas.UseMiddleware(func(next aio.HandlerFunc) aio.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			log.Println("i sie zesralo")
			err := next(w, r)
			log.Println("prrrrt", err)
			return err
		}
	})

	kutas.Get("/huj", func(ctx context.Context, _ aio.Empty) (aio.Empty, error) {
		return aio.Empty{}, aio.Error(http.StatusBadRequest, "nie podoba mi sie ten request", fmt.Errorf("test"))
	})

	err := app.Run(":8080")
	if err != nil {
		log.Panicf("app.ListenAndServe: %v", err)
	}
}

type (
	TestParamRequest struct {
		Id int `path:"id" validate:"gt=10"`
	}

	TestRequest struct {
		Limit        int          `query:"limit"`
		Offset       int          `query:"offset"`
		Name         string       `json:"name"`
		Age          int          `json:"age"`
		MyCustomEnum MyCustomEnum `json:"myCustomEnum"`
	}

	TestResponse struct {
		Success bool `json:"success"`
	}
)
