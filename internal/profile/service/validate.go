package service

import (
	p "fintrack-api/internal/profile"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var hexColorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

func validateProfile(in p.CreateProfile) error {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return fmt.Errorf("%w: name is required", p.ErrValidation)
	}

	login := normalizeLogin(in.Login)
	if login == "" {
		return fmt.Errorf("%w: login is required", p.ErrValidation)
	}

	if len(in.PasswordHash) == 0 {
		return fmt.Errorf("%w: password hash is required", p.ErrValidation)
	}

	if !hexColorPattern.MatchString(in.Color) {
		return fmt.Errorf("%w: invalid color format", p.ErrValidation)
	}

	if err := validateSalaryDates(in.SalaryDates); err != nil {
		return err
	}

	return nil
}

func validateSalaryDates(dates []int) error {
	copy := slices.Clone(dates)
	set := slices.Compact(copy)

	for _, d := range set {
		if d < 1 || d > 31 {
			return fmt.Errorf("%w: salary date must be between 1 and 31", p.ErrValidation)
		}
	}

	return nil
}
