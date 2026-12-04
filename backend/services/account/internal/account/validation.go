package account

import (
	"strings"
	"unicode/utf8"
)

const (
	minPasswordLength = 8
	maxNameLength     = 50
	maxPasswordBytes  = 72
)

type validationError struct {
	Field string `json:"field"`
	Code  string `json:"error"`
}

func (e *validationError) Error() string {
	return e.Field + ": " + e.Code
}

func (req *createUserRequest) validate() *validationError {
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Username = strings.TrimSpace(req.Username)

	textFields := []struct {
		name  string
		value string
	}{
		{"firstName", req.FirstName},
		{"lastName", req.LastName},
		{"username", req.Username},
	}
	for _, f := range textFields {
		if f.value == "" {
			return &validationError{Field: f.name, Code: "required"}
		}
		if utf8.RuneCountInString(f.value) > maxNameLength {
			return &validationError{Field: f.name, Code: "too_long"}
		}
	}

	if req.Password == "" {
		return &validationError{Field: "password", Code: "required"}
	}
	if utf8.RuneCountInString(req.Password) < minPasswordLength {
		return &validationError{Field: "password", Code: "too_short"}
	}
	if len(req.Password) > maxPasswordBytes {
		return &validationError{Field: "password", Code: "too_long"}
	}

	if !req.Role.valid() {
		return &validationError{Field: "role", Code: "invalid"}
	}

	return nil
}

func (req *updateRoleRequest) validate() *validationError {
	if !req.Role.valid() {
		return &validationError{Field: "role", Code: "invalid"}
	}
	return nil
}
