package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sevenpay/backend/libs/auth"
)

// serve sends a request with the Authorization header through the middleware. It returns the response, the user the
// next handler found in the context and whether it found one; false also when the next handler did not run.
func serve(t *testing.T, middleware func(http.Handler) http.Handler, authorization string) (
	*httptest.ResponseRecorder, auth.User, bool,
) {
	t.Helper()

	var user auth.User
	var found bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, found = auth.UserFromContext(r.Context())
	})
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if authorization != "" {
		r.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	middleware(next).ServeHTTP(rec, r)

	return rec, user, found
}

func issue(t *testing.T, tokens *auth.Tokens, user auth.User) string {
	t.Helper()

	token, err := tokens.Issue(user)
	require.NoError(t, err)

	return token
}

func TestRequire(t *testing.T) {
	t.Parallel()

	tokens := newTokens(t)
	merchant := auth.User{ID: 7, Role: auth.RoleMerchant}
	token := issue(t, tokens, merchant)

	t.Run("valid token", func(t *testing.T) {
		t.Parallel()

		rec, user, found := serve(t, tokens.Require, "bearer "+token)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.True(t, found)
		assert.Equal(t, merchant, user, "the scheme is case-insensitive")
	})

	tests := []struct {
		name          string
		authorization string
	}{
		{name: "no header", authorization: ""},
		{name: "other scheme", authorization: "Basic " + token},
		{name: "empty token", authorization: "Bearer "},
		{name: "invalid token", authorization: "Bearer not-a-token"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rec, _, found := serve(t, tokens.Require, tc.authorization)

			assert.Equal(t, http.StatusUnauthorized, rec.Code)
			assert.Equal(t, "Bearer", rec.Header().Get("WWW-Authenticate"))
			assert.JSONEq(t, `{"error":"missing or invalid token"}`, rec.Body.String())
			assert.False(t, found, "the next handler must not run")
		})
	}
}

func TestRequireRole(t *testing.T) {
	t.Parallel()

	tokens := newTokens(t)
	requireAdmin := tokens.RequireRole(auth.RoleAdmin)

	t.Run("user with the role", func(t *testing.T) {
		t.Parallel()

		admin := auth.User{ID: 1, Role: auth.RoleAdmin}
		rec, user, _ := serve(t, requireAdmin, "Bearer "+issue(t, tokens, admin))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, admin, user)
	})

	t.Run("user without the role", func(t *testing.T) {
		t.Parallel()

		merchant := auth.User{ID: 7, Role: auth.RoleMerchant}
		rec, _, found := serve(t, requireAdmin, "Bearer "+issue(t, tokens, merchant))

		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.JSONEq(t, `{"error":"forbidden"}`, rec.Body.String())
		assert.False(t, found, "the next handler must not run")
	})

	t.Run("no token", func(t *testing.T) {
		t.Parallel()

		rec, _, _ := serve(t, requireAdmin, "")

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}
