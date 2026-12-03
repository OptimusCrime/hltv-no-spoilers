package api

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/go-chi/chi/v5/middleware"

	"github.com/optimuscrime/hltv-no-spoilers/internal/render"
	"github.com/optimuscrime/hltv-no-spoilers/internal/reqid"
	"github.com/optimuscrime/hltv-no-spoilers/internal/resterr"
)

// RequestLogger logs one structured line per request once it completes:
// 5xx at error, 4xx at warn, health checks at debug and everything else at
// info. Pair it with reqid.Middleware upstream for request_id to be set.
func (s *Server) RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		next.ServeHTTP(ww, r)

		status := ww.Status()
		if status == 0 {
			status = http.StatusOK
		}

		level := slog.LevelInfo
		switch {
		case status >= 500:
			level = slog.LevelError
		case status >= 400:
			level = slog.LevelWarn
		case r.URL.Path == healthPath:
			level = slog.LevelDebug
		}

		s.log.LogAttrs(r.Context(), level, "http request",
			slog.String("request_id", reqid.From(r.Context())),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("query", r.URL.RawQuery),
			slog.Int("status", status),
			slog.Int("bytes", ww.BytesWritten()),
			slog.Duration("duration", time.Since(start)),
		)
	})
}

// Recoverer turns a panic in a handler into a logged error, with stack,
// and a JSON 500.
func (s *Server) Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			// A deliberate abort is net/http's to handle.
			if rec == http.ErrAbortHandler {
				panic(rec)
			}
			s.log.Error("panic recovered in handler",
				"request_id", reqid.From(r.Context()),
				"method", r.Method,
				"path", r.URL.Path,
				"panic", rec,
				"stack", string(debug.Stack()))
			render.JSON(w, r, resterr.New("internal server error", http.StatusInternalServerError))
		}()
		next.ServeHTTP(w, r)
	})
}
