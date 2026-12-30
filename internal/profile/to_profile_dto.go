package profile

func ToProfileDTO(profile Profile) ProfileDTO {
	salaryDates := profile.SalaryDates
	if salaryDates == nil {
		salaryDates = []int{}
	}

	return ProfileDTO{
		ID:           profile.ID,
		Name:         profile.Name,
		Login:        profile.Login,
		Color:        profile.Color,
		BalanceCents: profile.BalanceCents,
		SalaryDates:  salaryDates,
		CreatedAt:    profile.CreatedAt.UTC(),
		UpdatedAt:    profile.UpdatedAt.UTC(),
	}
}
