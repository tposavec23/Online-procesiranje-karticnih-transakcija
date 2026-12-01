package account

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// Returned for both an unknown username and a wrong password,
// so the response does not reveal whether the account exists.
var errInvalidCredentials = errors.New("invalid username or password")

type AuthService struct {
	repo *UserRepository
}

func NewAuthService(repo *UserRepository) *AuthService {
	return &AuthService{repo: repo}
}

func (s *AuthService) login(ctx context.Context, username, password string) (User, error) {
	u, err := s.repo.findByUsername(ctx, username)
	if errors.Is(err, errUserNotFound) {
		return User{}, errInvalidCredentials
	}
	if err != nil {
		return User{}, fmt.Errorf("login: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return User{}, errInvalidCredentials
	}

	if !u.Active {
		return User{}, errInvalidCredentials
	}

	return u, nil
}

type UserService struct {
	repo *UserRepository
}

func NewUserService(repo *UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) listUsers(ctx context.Context) ([]User, error) {
	return s.repo.findAll(ctx)
}

func (s *UserService) createUser(ctx context.Context, req createUserRequest) (User, error) {
	hash, err := hashPassword(req.Password)
	if err != nil {
		return User{}, err
	}

	u := User{
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Username:     req.Username,
		PasswordHash: hash,
		Role:         req.Role,
	}

	return s.repo.insert(ctx, u)
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}
