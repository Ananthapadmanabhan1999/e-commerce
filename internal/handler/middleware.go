package handler

import (
	"context"
	"net/http"
	"strconv"
)

type userIDKey struct{}

// UserIDHeader identifies the caller. This is a placeholder for real
// authentication (e.g. a JWT) to keep the boilerplate simple.
const UserIDHeader = "X-User-ID"

// RequireUser rejects requests without a valid X-User-ID header and stores the
// user ID in the request context.
func RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.Header.Get(UserIDHeader), 10, 64)
		if err != nil || id <= 0 {
			writeError(w, http.StatusUnauthorized, "missing or invalid "+UserIDHeader+" header")
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func userIDFromContext(ctx context.Context) int64 {
	id, _ := ctx.Value(userIDKey{}).(int64)
	return id
}
