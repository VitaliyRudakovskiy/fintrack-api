package profile

import "time"

type Profile struct {
	ID           int64
	Name         string
	Login        string
	PasswordHash string
	Color        string
	BalanceCents int64
	SalaryDates  []int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type ProfileDTO struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Login        string    `json:"login"`
	Color        string    `json:"color"`
	BalanceCents int64     `json:"balance_cents"`
	SalaryDates  []int     `json:"salary_dates"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type ProfileSummaryDTO struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type CreateProfile struct {
	Name         string
	Login        string
	PasswordHash string
	Color        string
	SalaryDates  []int
}

type CreateProfileInput struct {
	Name        string `json:"name"`
	Login       string `json:"login"`
	Password    string `json:"password"`
	Color       string `json:"color"`
	SalaryDates []int  `json:"salary_dates"`
}

type UpdatePasswordRequest struct {
	NewPassword string `json:"new_password"`
}
