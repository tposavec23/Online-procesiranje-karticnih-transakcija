// Package auth issues and verifies the JSON Web Tokens that identify a signed-in user of the 7pay services. The account
// service issues a token at login, and the services the app calls verify it with the same secret (HS256).
package auth

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	issuer          = "sevenpay-account"
	tokenTTL        = 8 * time.Hour
	minSecretLength = 32 // HS256 needs a key of at least 256 bits
)

// ErrInvalidToken is wrapped by every error Verify returns, whatever the reason the token is rejected. An error
// wrapping it never contains the token.
var ErrInvalidToken = errors.New("auth: invalid token")

// Role is the role of a user, with the values the account service stores.
type Role string

// The roles a token can carry.
const (
	RoleMerchant Role = "MERCHANT"
	RoleAdmin    Role = "ADMIN"
)

// User is the signed-in user a token identifies.
type User struct {
	ID   int
	Role Role
}

type claims struct {
	Role Role `json:"role"`
	jwt.RegisteredClaims
}

// Tokens issues and verifies tokens. It is safe for concurrent use.
type Tokens struct {
	secret []byte
}

// New returns Tokens that sign and verify with the shared secret, or an error if the secret is shorter than 32 bytes.
func New(secret string) (*Tokens, error) {
	if len(secret) < minSecretLength {
		return nil, fmt.Errorf("auth: secret must be at least %d bytes, got %d", minSecretLength, len(secret))
	}

	return &Tokens{secret: []byte(secret)}, nil
}

// Issue returns a signed token for the user, valid for 8 hours, or an error for a user Verify would reject.
func (t *Tokens) Issue(u User) (string, error) {
	if err := u.validate(); err != nil {
		return "", fmt.Errorf("auth: %w", err)
	}

	now := time.Now()
	c := claims{
		Role:      u.Role,
		Issuer:    issuer,
		Subject:   strconv.Itoa(u.ID),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(tokenTTL)),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(t.secret)
	if err != nil {
		return "", fmt.Errorf("auth: sign token: %w", err)
	}

	return token, nil
}

// Verify returns the user of a valid token, or an error wrapping ErrInvalidToken.
func (t *Tokens) Verify(token string) (User, error) {
	var c claims
	_, err := jwt.ParseWithClaims(token, &c,
		func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuer(issuer),
	)
	if err != nil {
		return User{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}

	id, err := strconv.Atoi(c.Subject)
	if err != nil {
		return User{}, fmt.Errorf("%w: subject is not a user id", ErrInvalidToken)
	}
	u := User{ID: id, Role: c.Role}
	if err := u.validate(); err != nil {
		return User{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}

	return u, nil
}

func (u User) validate() error {
	switch {
	case u.ID < 1:
		return fmt.Errorf("user id %d is not positive", u.ID)
	case u.Role != RoleMerchant && u.Role != RoleAdmin:
		return fmt.Errorf("unknown role %q", u.Role)
	}

	return nil
}
