package tasks

import (
	"context"

	"github.com/Dmitro44/relper/internal/entities/task"
	"github.com/google/uuid"
)

type Repository interface {
	ListByUser(ctx context.Context, userID uuid.UUID, done *bool) ([]task.Task, error)
	GetByID(ctx context.Context, id uuid.UUID) (*task.Task, error)
	Create(ctx context.Context, input CreateInput) (*task.Task, error)
	Update(ctx context.Context, id, userID uuid.UUID, admin bool, input UpdateInput) (*task.Task, error)
	Delete(ctx context.Context, id, userID uuid.UUID, admin bool) error
}

type CreateInput struct {
	UserID      uuid.UUID
	Title       string
	Description string
	PlaceID     uuid.UUID
	Done        bool
}

type UpdateInput struct {
	Title       *string
	Description *string
	PlaceID     *uuid.UUID
	Done        *bool
}
