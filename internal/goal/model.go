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
