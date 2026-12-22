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
	err := validate(in.Name, in.Login, in.Color, in.SalaryDates)
	if err != nil {
		return err
	}

	if len(in.PasswordHash) == 0 {
		return fmt.Errorf("%w: password hash is required", p.ErrValidation)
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
	copy := slices.Clone(dates)
	set := slices.Compact(copy)

	for _, d := range set {
		if d < 1 || d > 31 {
			return fmt.Errorf("%w: salary date must be between 1 and 31", p.ErrValidation)
		}
	}

	return nil
}
