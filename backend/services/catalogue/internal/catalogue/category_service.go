package catalogue

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	maxCategoryNameLength        = 100 // the length of the database column
	maxCategoryDescriptionLength = 500
)

// CategoryService holds the category rules.
type CategoryService struct {
	repo *CategoryRepository
}

// fieldError describes an invalid field. It is sent to the app as {"field": ..., "error": ...}.
type fieldError struct {
	Field string `json:"field"`
	Code  string `json:"error"`
}

func NewCategoryService(repo *CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) fetchAll(ctx context.Context) ([]Category, error) {
	categories, err := s.repo.fetchAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	return categories, nil
}

func (s *CategoryService) fetchByID(ctx context.Context, id int) (Category, error) {
	category, err := s.repo.fetchByID(ctx, id)
	if err != nil {
		return Category{}, fmt.Errorf("get category: %w", err)
	}
	return category, nil
}

func (s *CategoryService) create(ctx context.Context, name, description string) (Category, error) {
	name, description, verr := validateCategory(name, description)
	if verr != nil {
		return Category{}, verr
	}

	category, err := s.repo.create(ctx, name, description)
	if err != nil {
		return Category{}, fmt.Errorf("add category: %w", err)
	}
	return category, nil
}

func (s *CategoryService) update(ctx context.Context, id int, name, description string) (Category, error) {

	name, description, verr := validateCategory(name, description)
	if verr != nil {
		return Category{}, verr
	}

	category, err := s.repo.update(ctx, id, name, description)
	if err != nil {
		return Category{}, fmt.Errorf("change category: %w", err)
	}
	return category, nil
}

func (s *CategoryService) remove(ctx context.Context, id int) error {
	if err := s.repo.remove(ctx, id); err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	return nil
}

func (e *fieldError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Code)
}

// validateCategory trims the input and checks it. The name is required, the description is optional.
func validateCategory(name, description string) (string, string, *fieldError) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)

	switch {
	case name == "":
		return "", "", &fieldError{Field: "name", Code: "required"}
	case utf8.RuneCountInString(name) > maxCategoryNameLength:
		return "", "", &fieldError{Field: "name", Code: "too_long"}
	case utf8.RuneCountInString(description) > maxCategoryDescriptionLength:
		return "", "", &fieldError{Field: "description", Code: "too_long"}
	}

	return name, description, nil
}
