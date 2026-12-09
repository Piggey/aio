package middleware

import (
	"compress/gzip"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/Piggey/aio"
)

// Gzip compresses responses with the given level when the client accepts gzip (Accept-Encoding)
// and decompresses request bodies sent with Content-Encoding: gzip.
// Responses without a body (1xx, 204, 304) and responses that already have Content-Encoding are not compressed.
// It panics when level is not a valid compress/gzip level.
func Gzip(level int) aio.Middleware {
	_, err := gzip.NewWriterLevel(nil, level)
	if err != nil {
		panic(fmt.Errorf("aio: middleware.Gzip: %w", err))
	}

	return func(next aio.HandlerFunc) aio.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			if isGzipped(r.Header.Get("Content-Encoding")) {
				gzr, err := gzip.NewReader(r.Body)
				if err != nil {
					return aio.Error(http.StatusBadRequest, "Invalid gzip request body", err)
				}
				defer gzr.Close()

				r = r.Clone(r.Context())
				r.Body = gzr
				r.ContentLength = -1
				r.Header.Del("Content-Encoding")
				r.Header.Del("Content-Length")
			}

			w.Header().Add("Vary", "Accept-Encoding")

			if !acceptsGzip(r.Header.Values("Accept-Encoding")) {
				return next(w, r)
			}

			gzw := &gzipResponseWriter{ResponseWriter: w, level: level}
			defer func() { _ = gzw.close() }()

			return next(gzw, r)
		}
	}
}

func isGzipped(contentEncoding string) bool {
	encoding := strings.TrimSpace(contentEncoding)
	return strings.EqualFold(encoding, "gzip") || strings.EqualFold(encoding, "x-gzip")
}

func acceptsGzip(acceptEncodings []string) bool {
	gzipQ, starQ := -1.0, -1.0

	for _, acceptEncoding := range acceptEncodings {
		for part := range strings.SplitSeq(acceptEncoding, ",") {
			coding, params, _ := strings.Cut(part, ";")
			coding = strings.TrimSpace(coding)
			q := qualityOf(params)

			switch {
			case strings.EqualFold(coding, "gzip"), strings.EqualFold(coding, "x-gzip"):
				gzipQ = max(gzipQ, q)
			case coding == "*":
				starQ = max(starQ, q)
			}
		}
	}

	if gzipQ >= 0 {
		return gzipQ > 0
	}

	return starQ > 0
}

func qualityOf(params string) float64 {
	for param := range strings.SplitSeq(params, ";") {
		name, value, _ := strings.Cut(param, "=")
		name = strings.TrimSpace(name)
		if !strings.EqualFold(name, "q") {
			continue
		}

		value = strings.TrimSpace(value)
		q, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return 0
		}

		return q
	}

	return 1
}

func hasBody(status int) bool {
	return status >= http.StatusOK && status != http.StatusNoContent && status != http.StatusNotModified
}

type gzipResponseWriter struct {
	http.ResponseWriter
	level       int
	gzw         *gzip.Writer
	wroteHeader bool
}

func (w *gzipResponseWriter) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}

	if status < 200 {
		w.ResponseWriter.WriteHeader(status)
		return
	}

	w.wroteHeader = true

	h := w.Header()
	if hasBody(status) && h.Get("Content-Encoding") == "" {
		h.Set("Content-Encoding", "gzip")
		h.Del("Content-Length")
		w.gzw, _ = gzip.NewWriterLevel(w.ResponseWriter, w.level)
	}

	w.ResponseWriter.WriteHeader(status)
}

func (w *gzipResponseWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		if w.Header().Get("Content-Type") == "" {
			contentType := http.DetectContentType(b)
			w.Header().Set("Content-Type", contentType)
		}

		w.WriteHeader(http.StatusOK)
	}

	if w.gzw == nil {
		return w.ResponseWriter.Write(b)
	}

	return w.gzw.Write(b)
}

func (w *gzipResponseWriter) Flush() {
	if w.gzw != nil {
		_ = w.gzw.Flush()
	}

	flusher, ok := w.ResponseWriter.(http.Flusher)
	if ok {
		flusher.Flush()
	}
}

func (w *gzipResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *gzipResponseWriter) close() error {
	if w.gzw == nil {
		return nil
	}

	return w.gzw.Close()
}
