package main

import (
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/Piggey/aio"
	"github.com/Piggey/aio/middleware"
)

type Tick struct {
	N    int       `json:"n"`
	Time time.Time `json:"time"`
}

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)

	app := aio.New("sse example", "v1.0.0")
	app.UseMiddleware(middleware.Recover())

	app.GetStd("/events", func(w http.ResponseWriter, r *http.Request) error {
		count := 10
		if s := r.URL.Query().Get("count"); s != "" {
			n, err := strconv.Atoi(s)
			if err != nil || n <= 0 {
				return aio.Error(http.StatusBadRequest, "count has to be a positive integer", err)
			}
			count = n
		}

		rc := http.NewResponseController(w)

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.WriteHeader(http.StatusOK)

		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for i := 1; i <= count; i++ {
			select {
			case <-r.Context().Done():
				slog.Debug("sse client disconnected")
				return nil
			case now := <-ticker.C:
				data, err := json.Marshal(Tick{N: i, Time: now})
				if err != nil {
					return err
				}

				// Po WriteHeader zwrocenie bledu nie zmieni juz statusu, wiec bledy zapisu tylko logujemy.
				_, err = fmt.Fprintf(w, "id: %d\nevent: tick\ndata: %s\n\n", i, data)
				if err != nil {
					slog.Debug("sse write failed", slog.Any("err", err))
					return nil
				}

				err = rc.Flush()
				if err != nil {
					slog.Debug("sse flush failed", slog.Any("err", err))
					return nil
				}
			}
		}

		_, _ = fmt.Fprint(w, "event: done\ndata: {}\n\n")
		_ = rc.Flush()
		return nil
	}, aio.WithSummary("Strumien zdarzen SSE"), aio.WithDescription("Odpowiada text/event-stream, zdarzenie co sekunde."))

	err := app.Run(":8080")
	if err != nil {
		log.Fatalf("app.Run: %v", err)
	}
}
