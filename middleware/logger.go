package middleware

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/Piggey/aio"
)

// Logger logs every incoming request using logger (slog.Default() when nil).
// Requests that end with an error are logged at ERROR level, the rest at INFO.
func Logger(logger *slog.Logger) aio.Middleware {
	if logger == nil {
		logger = slog.Default()
	}

	return func(next aio.HandlerFunc) aio.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			var buf bytes.Buffer
			r.Body = io.NopCloser(io.TeeReader(r.Body, &buf))

			attrs := []slog.Attr{
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.String("userAgent", r.UserAgent()),
				slog.Any("queryParams", r.URL.Query()),
			}

			start := time.Now()
			defer func() {
				attrs = append(attrs, slog.Duration("duration", time.Since(start)))
				attrs = append(attrs, slog.String("body", buf.String()))
			}()

			err := next(w, r)
			if err != nil {
				attrs = append(attrs, slog.String("err", err.Error()))

				status := http.StatusInternalServerError
				httpErr, ok := errors.AsType[aio.HTTPError](err)
				if ok {
					status = httpErr.Status
				}
				attrs = append(attrs, slog.Int("status", status))

				logger.LogAttrs(r.Context(), slog.LevelError, "request", attrs...)
				return err
			}

			attrs = append(attrs, slog.Int("status", http.StatusOK))
			logger.LogAttrs(r.Context(), slog.LevelInfo, "request", attrs...)
			return nil
		}
	}
}
