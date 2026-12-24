package category

import "time"

const (
	Income  = "income"
	Expense = "expense"
)

type Category struct {
	ID        int64
	Name      string
	Type      string
	Icon      *string
	Color     *string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CreateCategory struct {
	Name  string  `json:"name"`
	Type  string  `json:"type"`
	Icon  *string `json:"icon"`
	Color *string `json:"color"`
}
