package service

import (
	p "fintrack-api/internal/profile"
	"fmt"
	"regexp"
	"strings"
)

const (
	minPasswordLength = 8
	maxPasswordLength = 72
)

var hexColorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

func validatePassword(password string) error {
	if len(password) < minPasswordLength {
		return fmt.Errorf("%w: password must be at least %d characters", p.ErrValidation, minPasswordLength)
	}

	if len(password) > maxPasswordLength {
		return fmt.Errorf("%w: password must be at most %d bytes", p.ErrValidation, maxPasswordLength)
	}

	return nil
}

func validateProfileInput(in p.CreateProfileInput) error {
	err := validate(in.Name, in.Login, in.Color, in.SalaryDates)
	if err != nil {
		return err
	}

	if len(in.Password) == 0 {
		return fmt.Errorf("%w: password is required", p.ErrValidation)
	}

	return nil
}

func validate(name, login, color string, dates []int) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return fmt.Errorf("%w: name is required", p.ErrValidation)
	}

	log := normalizeLogin(login)
	if log == "" {
		return fmt.Errorf("%w: login is required", p.ErrValidation)
	}

	if !hexColorPattern.MatchString(color) {
		return fmt.Errorf("%w: invalid color format", p.ErrValidation)
	}

	if err := validateSalaryDates(dates); err != nil {
		return err
	}

	return nil
}

func validateSalaryDates(dates []int) error {
	seen := make(map[int]struct{}, len(dates))

	for _, d := range dates {
		if d < 1 || d > 31 {
			return fmt.Errorf("%w: salary date must be between 1 and 31, got %d", p.ErrValidation, d)
		}

		if _, ok := seen[d]; ok {
			return fmt.Errorf("%w: duplicate salary date %d", p.ErrValidation, d)
		}

		seen[d] = struct{}{}
	}

	return nil
}
