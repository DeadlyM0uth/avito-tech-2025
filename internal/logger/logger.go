package logger

import (
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

type Logger struct {
	*slog.Logger
}

func NewLogger(w io.Writer) *Logger {
	handler := slog.NewTextHandler(w, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})

	return &Logger{
		Logger: slog.New(handler),
	}

}

func SlogLogger(logger *Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			defer func() {
				duration := time.Since(start)

				attributes := []any{
					"method", r.Method,
					"path", r.URL.Path,
					"status", ww.Status(),
					"duration", duration,
					"bytes", ww.BytesWritten(),
					"user_agent", r.UserAgent(),
					"io", r.RemoteAddr,
					"protocol", r.Proto,
				}

				if r.URL.RawQuery != "" {
					attributes = append(attributes, "query", r.URL.RawQuery)
				}

				// Log level based on status code
				if ww.Status() >= 400 {
					logger.ErrorContext(r.Context(), "request failed", attributes...)
				} else {
					logger.InfoContext(r.Context(), "request completed", attributes...)
				}

			}()

			next.ServeHTTP(ww, r)

		})
	}
}
