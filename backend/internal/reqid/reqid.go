// Package reqid attaches a unique ID to every HTTP request so a single
// request's log lines can be correlated.
package reqid

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

// HeaderName is the response header the request ID is echoed in.
const HeaderName = "X-Request-Id"

type ctxKey struct{}

// Middleware assigns each request a random UUID (v4), stores it on the
// request context, and echoes it in the X-Request-Id response header. An
// inbound X-Request-Id is deliberately ignored so the value is always a
// well-formed UUID we generated.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := uuid.NewString()
		w.Header().Set(HeaderName, id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
	})
}

// From returns the request ID stored on ctx, or "" if the middleware did
// not run.
func From(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}
