// Package render provides HTTP response helpers.
package render

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/optimuscrime/hltv-no-spoilers/internal/reqid"
	"github.com/optimuscrime/hltv-no-spoilers/internal/resterr"
)

// JSON writes v as a JSON response. If v is a resterr.Resterr it is
// rendered as {"error": "..."} with its status code.
//
// Error responses are logged: 5xx at error (bugs, or HLTV failing us), 4xx
// at warn. Successful responses are left to the request logger.
//
// The message of a 5xx is not sent to the client; it may hold upstream
// details that are of no use there.
func JSON(w http.ResponseWriter, r *http.Request, v any) {
	w.Header().Set("Content-Type", "application/json")

	if re, ok := v.(resterr.Resterr); ok {
		logError(r, re)
		msg := re.Err.Error()
		if re.StatusCode >= http.StatusInternalServerError {
			msg = http.StatusText(re.StatusCode)
		}
		w.WriteHeader(re.StatusCode)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
		return
	}

	// Encode to a buffer first so a failure can still become a clean 500.
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(v); err != nil {
		slog.ErrorContext(r.Context(), "failed to encode response",
			"err", err, "path", r.URL.Path, "request_id", reqid.From(r.Context()))
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	_, _ = w.Write(buf.Bytes())
}

func logError(r *http.Request, re resterr.Resterr) {
	level := slog.LevelWarn
	if re.StatusCode >= http.StatusInternalServerError {
		level = slog.LevelError
	}
	slog.LogAttrs(r.Context(), level, "error response",
		slog.Int("status", re.StatusCode),
		slog.String("error", re.Err.Error()),
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
		slog.String("request_id", reqid.From(r.Context())),
	)
}
