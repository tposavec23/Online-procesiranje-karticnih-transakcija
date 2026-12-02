package auth_test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sevenpay/backend/libs/auth"
)

const secret = "test-secret-of-at-least-32-bytes!"

func newTokens(t *testing.T) *auth.Tokens {
	t.Helper()

	tokens, err := auth.New(secret)
	require.NoError(t, err)

	return tokens
}

func validClaims() jwt.MapClaims {
	now := time.Now()
	return jwt.MapClaims{
		"iss":  "sevenpay-account",
		"sub":  "7",
		"role": "MERCHANT",
		"iat":  now.Unix(),
		"exp":  now.Add(time.Hour).Unix(),
	}
}

func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()

	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	require.NoError(t, err)

	return token
}

func TestNew(t *testing.T) {
	t.Parallel()

	_, err := auth.New(secret[:31])
	require.Error(t, err, "a secret shorter than 32 bytes is too weak for HS256")

	_, err = auth.New(secret[:32])
	require.NoError(t, err)
}

func TestIssue_invalidUser(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		user auth.User
	}{
		{name: "no id", user: auth.User{Role: auth.RoleMerchant}},
		{name: "unknown role", user: auth.User{ID: 7, Role: "OWNER"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := newTokens(t).Issue(tc.user)

			require.Error(t, err, "a token Verify would reject must not be issued")
		})
	}
}

func TestVerify_issuedToken(t *testing.T) {
	t.Parallel()

	tokens := newTokens(t)
	user := auth.User{ID: 7, Role: auth.RoleAdmin}

	token, err := tokens.Issue(user)
	require.NoError(t, err)
	got, err := tokens.Verify(token)

	require.NoError(t, err)
	assert.Equal(t, user, got)
}

func TestVerify_invalidToken(t *testing.T) {
	t.Parallel()

	without := func(key string) jwt.MapClaims {
		c := validClaims()
		delete(c, key)
		return c
	}
	with := func(key string, value any) jwt.MapClaims {
		c := validClaims()
		c[key] = value
		return c
	}
	key := []byte(secret)

	tests := []struct {
		name  string
		token string
	}{
		{name: "other secret", token: sign(t, jwt.SigningMethodHS256, []byte("another-secret-of-at-least-32-bytes"), validClaims())},
		{name: "other algorithm", token: sign(t, jwt.SigningMethodHS512, key, validClaims())},
		{name: "expired", token: sign(t, jwt.SigningMethodHS256, key, with("exp", time.Now().Add(-time.Minute).Unix()))},
		{name: "no expiry", token: sign(t, jwt.SigningMethodHS256, key, without("exp"))},
		{name: "no issuer", token: sign(t, jwt.SigningMethodHS256, key, without("iss"))},
		{name: "other issuer", token: sign(t, jwt.SigningMethodHS256, key, with("iss", "someone-else"))},
		{name: "subject not a number", token: sign(t, jwt.SigningMethodHS256, key, with("sub", "abc"))},
		{name: "subject zero", token: sign(t, jwt.SigningMethodHS256, key, with("sub", "0"))},
		{name: "unknown role", token: sign(t, jwt.SigningMethodHS256, key, with("role", "OWNER"))},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := newTokens(t).Verify(tc.token)

			require.ErrorIs(t, err, auth.ErrInvalidToken)
			assert.NotContains(t, err.Error(), tc.token, "the error must not contain the token")
		})
	}
}
