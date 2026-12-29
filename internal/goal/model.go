package goal

import "time"

const (
	StatusActive   = "active"
	StatusArchived = "archived"
)

type Goal struct {
	ID                  int64
	Name                string
	TargetCents         *int64
	CurrentCents        int64
	Status              string
	ArchivedAmountCents *int64
	ArchivedAt          *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type CreateGoal struct {
	Name        string
	TargetCents *int64
}

type GoalRequest struct {
	Name        string `json:"name"`
	TargetCents *int64 `json:"target_cents"`
}

type GoalDTO struct {
	ID                  int64      `json:"id"`
	Name                string     `json:"name"`
	TargetCents         *int64     `json:"target_cents"`
	CurrentCents        int64      `json:"current_cents"`
	Status              string     `json:"status"`
	ArchivedAmountCents *int64     `json:"archived_amount_cents"`
	ArchivedAt          *time.Time `json:"archived_at"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}
