package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"time"

	"github.com/Piggey/aio"
	"github.com/Piggey/aio/middleware"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type (
	Message struct {
		Text string `json:"text"`
	}

	Reply struct {
		Text string    `json:"text"`
		Time time.Time `json:"time"`
	}
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)

	app := aio.New("websocket example", "v1.0.0")
	app.UseMiddleware(middleware.Recover())

	app.GetStd("/ws", func(w http.ResponseWriter, r *http.Request) error {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			slog.Debug("websocket accept failed", slog.Any("err", err))
			return nil
		}
		defer conn.CloseNow()

		ctx := r.Context()
		for {
			var msg Message
			err := wsjson.Read(ctx, conn, &msg)
			if err != nil {
				if websocket.CloseStatus(err) == websocket.StatusNormalClosure || errors.Is(err, context.Canceled) {
					return nil
				}

				slog.Debug("websocket read failed", slog.Any("err", err))
				return nil
			}

			err = wsjson.Write(ctx, conn, Reply{Text: msg.Text, Time: time.Now()})
			if err != nil {
				slog.Debug("websocket write failed", slog.Any("err", err))
				return nil
			}
		}
	}, aio.WithSummary("Echo przez WebSocket"), aio.WithDescription("Upgrade do WebSocket; odsyla kazda wiadomosc JSON {text} z czasem."))

	err := app.Run(":8080")
	if err != nil {
		log.Fatalf("app.Run: %v", err)
	}
}
