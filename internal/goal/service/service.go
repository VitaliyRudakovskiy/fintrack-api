package service

import (
	"context"
	"fintrack-api/internal/goal"
	"fintrack-api/internal/goal/repository"
)

type Service interface {
	Create(ctx context.Context, in goal.CreateGoal) (goal.Goal, error)
	GetByID(ctx context.Context, id int64) (goal.Goal, error)
	List(ctx context.Context) ([]goal.Goal, error)
	Update(ctx context.Context, id int64, in goal.CreateGoal) (goal.Goal, error)
	Delete(ctx context.Context, id int64) error
}

type GoalService struct {
	repo repository.Repository
}

func NewService(repo repository.Repository) *GoalService {
	return &GoalService{repo: repo}
}

var _ Service = (*GoalService)(nil)
