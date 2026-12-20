package tags

import (
	"context"

	"github.com/Dmitro44/relper/internal/entities/tag"
	"github.com/google/uuid"
)

type Repository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*tag.Tag, error)
	List(ctx context.Context) ([]tag.Tag, error)
	Create(ctx context.Context, input CreateInput) (*tag.Tag, error)
	Update(ctx context.Context, id uuid.UUID, input UpdateInput) (*tag.Tag, error)
	Delete(ctx context.Context, id uuid.UUID) error
	AddToPlace(ctx context.Context, placeID, tagID, userID uuid.UUID) error
	RemoveFromPlace(ctx context.Context, placeID, tagID uuid.UUID) error
	ListByPlaces(ctx context.Context, placeIDs []uuid.UUID) (map[uuid.UUID][]tag.Tag, error)
}

type CreateInput struct {
	Name string
	Slug string
}

type UpdateInput struct {
	Name *string
	Slug *string
}
