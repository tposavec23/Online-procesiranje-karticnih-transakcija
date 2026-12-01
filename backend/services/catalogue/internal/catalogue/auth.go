package catalogue

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

var errInvalidToken = errors.New("invalid token")

type userIDKey struct{}

// Authenticator checks the JWT issued by the account service.
// The same JWT_SECRET must be used here and in the account service.
type Authenticator struct {
	secret []byte
}

func NewAuthenticator(secret string) *Authenticator {
	return &Authenticator{secret: []byte(secret)}
}

// parse returns the user id (the "sub" claim) of a valid token.
// Only HS256 is accepted and the token must have an expiry time.
func (a *Authenticator) parse(tokenString string) (int, error) {
	var c jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(tokenString, &c,
		func(*jwt.Token) (any, error) { return a.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, errInvalidToken
	}

	userID, err := strconv.Atoi(c.Subject)
	if err != nil || userID < 1 {
		return 0, errInvalidToken
	}
	return userID, nil
}

// Require wraps a handler so it only runs for requests with a valid token.
// The user id is then available through userIDFromContext.
func (a *Authenticator) Require(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenString, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || tokenString == "" {
			http.Error(w, "missing or invalid token", http.StatusUnauthorized)
			return
		}

		userID, err := a.parse(tokenString)
		if err != nil {
			http.Error(w, "missing or invalid token", http.StatusUnauthorized)
			return
		}

		next(w, r.WithContext(context.WithValue(r.Context(), userIDKey{}, userID)))
	}
}

func userIDFromContext(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(userIDKey{}).(int)
	return id, ok
}
