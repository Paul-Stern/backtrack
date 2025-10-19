package task

import (
	"context"

	"github.com/Paul-Stern/backtrack/domain"
)

type TaskRepository interface {
	Fetch(ctx context.Context, num int) (res []domain.Task, err error)
	GetByID(ctx context.Context, id uint) (domain.Task, error)
	Store(ctx context.Context, t *domain.Task) error
	Update(ctx context.Context, t *domain.Task) error
	Delete(ctx context.Context, id uint) error
}

type CategoryRepository interface {
	Fetch(ctx context.Context, num int) (res []domain.Category, err error)
	GetByID(ctx context.Context, id uint) (domain.Category, error)
	Store(ctx context.Context, c *domain.Category) error
	Update(ctx context.Context, c *domain.Category) error
	Delete(ctx context.Context, id uint) error
}

type Service struct {
	taskRepo     TaskRepository
	categoryRepo CategoryRepository
}

func NewService(taskRepo TaskRepository, categoryRepo CategoryRepository) *Service {
	return &Service{
		taskRepo:     taskRepo,
		categoryRepo: categoryRepo,
	}
}
