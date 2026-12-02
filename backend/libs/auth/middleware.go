package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

type userKey struct{}

// Require lets a request through only with a valid bearer token and puts its user in the request context, where
// UserFromContext finds it. Any other request gets 401 with the header WWW-Authenticate: Bearer.
func (t *Tokens) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := t.userFromRequest(r)
		if !ok {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, http.StatusUnauthorized, "missing or invalid token")
			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	})
}

// RequireRole returns a middleware that works like Require and also answers 403 when the user does not have the role.
func (t *Tokens) RequireRole(role Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return t.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, _ := UserFromContext(r.Context()) // Require has put the user in the context
			if user.Role != role {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}

			next.ServeHTTP(w, r)
		}))
	}
}

// UserFromContext returns the user that Require put in the context, and false when there is none.
func UserFromContext(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(userKey{}).(User)
	return user, ok
}

func (t *Tokens) userFromRequest(r *http.Request) (User, bool) {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
		return User{}, false
	}
	user, err := t.Verify(token)
	if err != nil {
		return User{}, false
	}

	return user, true
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message}) // the client has gone if writing fails
}
