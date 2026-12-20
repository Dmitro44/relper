package tags

import (
	"time"

	"github.com/Dmitro44/relper/internal/entities/tag"
	"github.com/google/uuid"
)

type CreateTagRequest struct {
	Body struct {
		Name string `json:"name"`
	}
}

type UpdateTagRequest struct {
	ID   uuid.UUID `path:"id"`
	Body struct {
		Name *string `json:"name,omitempty"`
	}
}

type GetTagRequest struct {
	ID uuid.UUID `path:"id"`
}

type ListTagsRequest struct{}

type DeleteTagRequest struct {
	ID uuid.UUID `path:"id"`
}

type TagItem struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type TagResponse struct {
	Body TagItem
}

type TagsResponse struct {
	Body []TagItem
}

func toTagItem(t tag.Tag) TagItem {
	return TagItem{
		ID:        t.ID,
		Name:      t.Name,
		CreatedAt: t.CreatedAt,
	}
}

func toTagItems(items []tag.Tag) []TagItem {
	out := make([]TagItem, 0, len(items))
	for _, item := range items {
		out = append(out, toTagItem(item))
	}

	return out
}
