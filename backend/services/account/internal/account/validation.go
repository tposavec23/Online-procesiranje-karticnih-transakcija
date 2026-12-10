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

	if verr := validateNames(req.FirstName, req.LastName, req.Username); verr != nil {
		return verr
	}

	if req.Password == "" {
		return &validationError{Field: "password", Code: "required"}
	}
	if verr := validatePassword(req.Password); verr != nil {
		return verr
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

func (req *updateUserRequest) validate() *validationError {
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Username = strings.TrimSpace(req.Username)

	if verr := validateNames(req.FirstName, req.LastName, req.Username); verr != nil {
		return verr
	}

	if req.Password != "" {
		if verr := validatePassword(req.Password); verr != nil {
			return verr
		}
	}

	return nil
}

func validateNames(firstName, lastName, username string) *validationError {
	textFields := []struct {
		name  string
		value string
	}{
		{"firstName", firstName},
		{"lastName", lastName},
		{"username", username},
	}
	for _, f := range textFields {
		if f.value == "" {
			return &validationError{Field: f.name, Code: "required"}
		}
		if utf8.RuneCountInString(f.value) > maxNameLength {
			return &validationError{Field: f.name, Code: "too_long"}
		}
	}
	return nil
}

func validatePassword(password string) *validationError {
	if utf8.RuneCountInString(password) < minPasswordLength {
		return &validationError{Field: "password", Code: "too_short"}
	}
	if len(password) > maxPasswordBytes {
		return &validationError{Field: "password", Code: "too_long"}
	}
	return nil
}
