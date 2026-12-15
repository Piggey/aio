package middleware

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/Piggey/aio"
)

// BodyLimit limits request bodies to limit bytes with http.MaxBytesReader.
// A request whose Content-Length is over the limit is rejected before the rest of the chain runs;
// otherwise an error further down the chain that wraps *http.MaxBytesError
// (e.g. returned by a typed handler binding the body) becomes 413 Request Entity Too Large.
// Placed after Gzip, it limits the decompressed body.
// It panics when limit is negative.
func BodyLimit(limitBytes int64) aio.Middleware {
	if limitBytes < 0 {
		panic(fmt.Errorf("aio: middleware.BodyLimit: negative limit %d", limitBytes))
	}

	return func(next aio.HandlerFunc) aio.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			if r.ContentLength > limitBytes {
				return aio.Error(http.StatusRequestEntityTooLarge, http.StatusText(http.StatusRequestEntityTooLarge), &http.MaxBytesError{Limit: limitBytes})
			}

			if r.Body != nil && r.Body != http.NoBody {
				r.Body = http.MaxBytesReader(w, r.Body, limitBytes)
			}

			err := next(w, r)
			if err != nil {
				if maxBytesErr, ok := errors.AsType[*http.MaxBytesError](err); ok {
					return aio.Error(http.StatusRequestEntityTooLarge, http.StatusText(http.StatusRequestEntityTooLarge), maxBytesErr)
				}

				return err
			}

			return nil
		}
	}
}
