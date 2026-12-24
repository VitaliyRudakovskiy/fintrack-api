package service

import (
	"fintrack-api/internal/category"
	"fmt"
	"regexp"
	"strings"
)

var hexColorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

func normalizeName(name string) string {
	return strings.TrimSpace(name)
}

func normalizeIcon(icon *string) *string {
	if icon == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*icon)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func normalizeColor(color *string) *string {
	if color == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*color)
	if trimmed == "" {
		return nil
	}
	uppercase := strings.ToUpper(trimmed)
	return &uppercase
}

func validate(name, categoryType string, color *string) error {
	if name == "" {
		return fmt.Errorf("name is required: %w", category.ErrValidation)
	}

	if categoryType != category.Income && categoryType != category.Expense {
		return fmt.Errorf("type is invalid: %w", category.ErrValidation)
	}

	if color != nil {
		if !hexColorPattern.MatchString(*color) {
			return fmt.Errorf("invalid color format: %w", category.ErrValidation)
		}
	}

	return nil
}
