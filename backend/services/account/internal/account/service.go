package account

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"golang.org/x/crypto/bcrypt"
)

// Returned for both an unknown username and a wrong password,
// so the response does not reveal whether the account exists.
var errInvalidCredentials = errors.New("invalid username or password")
var errOwnRoleChange = errors.New("cannot change own role")
var errForbidden = errors.New("actor is not an active admin")

type AuthService struct {
	repo *UserRepository
}

type CreateUserInput struct {
	FirstName string
	LastName  string
	Username  string
	Password  string
	Role      Role
}

type UpdateUserInput struct {
	ID        int
	FirstName string
	LastName  string
	Username  string
	Password  string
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

func (s *UserService) createUser(ctx context.Context, in CreateUserInput) (User, error) {
	hash, err := hashPassword(in.Password)
	if err != nil {
		return User{}, err
	}

	u := User{
		FirstName:    in.FirstName,
		LastName:     in.LastName,
		Username:     in.Username,
		PasswordHash: hash,
		Role:         in.Role,
	}

	return s.repo.insert(ctx, u)
}

func (s *UserService) updateRole(ctx context.Context, actorID, id int, role Role) (User, error) {
	if actorID == id {
		return User{}, errOwnRoleChange
	}
	return s.repo.updateRole(ctx, id, role, func(adminIDs []int) error {
		if !slices.Contains(adminIDs, actorID) {
			return errForbidden
		}
		return nil
	})
}

func (s *UserService) updateUser(ctx context.Context, in UpdateUserInput) (User, error) {
	u := User{
		ID:        in.ID,
		FirstName: in.FirstName,
		LastName:  in.LastName,
		Username:  in.Username,
	}

	if in.Password != "" {
		hash, err := hashPassword(in.Password)
		if err != nil {
			return User{}, err
		}
		u.PasswordHash = hash
	}

	return s.repo.update(ctx, u)
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}
