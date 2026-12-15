package main

import (
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/Piggey/aio"
	"github.com/Piggey/aio/middleware"
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)

	app := aio.New("std example", "v1.0.0", aio.WithDebug(true))
	app.UseMiddleware(middleware.Recover(), middleware.BodyLimit(1<<20))

	var mu sync.Mutex
	files := map[string][]byte{"hello.txt": []byte("czesc!\n")}

	app.GetStd("/files/{name}", func(w http.ResponseWriter, r *http.Request) error {
		mu.Lock()
		content, ok := files[r.PathValue("name")]
		mu.Unlock()

		if !ok {
			return aio.ErrNotFound
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, err := w.Write(content)
		return err
	}, aio.WithSummary("Pobiera plik"), aio.WithErrorStatusCodes(http.StatusNotFound))

	app.PutStd("/files/{name}", func(w http.ResponseWriter, r *http.Request) error {
		content, err := io.ReadAll(r.Body)
		if err != nil {
			return err // BodyLimit zamieni *http.MaxBytesError na 413
		}

		mu.Lock()
		files[r.PathValue("name")] = content
		mu.Unlock()

		w.WriteHeader(http.StatusNoContent)
		return nil
	}, aio.WithSummary("Zapisuje plik"))

	// Grupy tez maja wersje Std.
	legacy := app.Group("/legacy")
	legacy.GetStd("/time", func(w http.ResponseWriter, r *http.Request) error {
		_, err := fmt.Fprintln(w, time.Now().Format(time.RFC3339))
		return err
	})

	err := app.Run(":8080")
	if err != nil {
		log.Fatalf("app.Run: %v", err)
	}
}
