package tags

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"unicode"

	"github.com/Dmitro44/relper/internal/entities/tag"
	apperr "github.com/Dmitro44/relper/internal/errors"
	tagsrepo "github.com/Dmitro44/relper/internal/repositories/tags"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type TagService struct {
	repo tagsrepo.Repository
}

type CreateInput struct {
	Name string
}

type UpdateInput struct {
	Name *string
}

func NewTagService(repo tagsrepo.Repository) *TagService {
	return &TagService{
		repo: repo,
	}
}

func (t *TagService) GetByID(ctx context.Context, id uuid.UUID) (*tag.Tag, error) {
	tagEntity, err := t.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, tagsrepo.ErrNotFound) {
			return nil, apperr.NewNotFoundError("tag not found")
		}
		return nil, apperr.NewInternalError("failed to get tag", err)
	}

	return tagEntity, nil
}

func (t *TagService) List(ctx context.Context) ([]tag.Tag, error) {
	items, err := t.repo.List(ctx)
	if err != nil {
		return nil, apperr.NewInternalError("failed to list tags", err)
	}

	return items, nil
}

func (t *TagService) Create(ctx context.Context, input CreateInput) (*tag.Tag, error) {
	name, err := normalizeName(input.Name)
	if err != nil {
		return nil, err
	}

	tagEntity, err := t.repo.Create(ctx, tagsrepo.CreateInput{
		Name: name,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, apperr.NewConflictError("tag with this name already exists")
		}
		return nil, apperr.NewInternalError("failed to create tag", err)
	}
	slog.InfoContext(ctx, "tag created", "tag_id", tagEntity.ID)

	return tagEntity, nil
}

func (t *TagService) Update(ctx context.Context, id uuid.UUID, input UpdateInput) (*tag.Tag, error) {
	var name *string
	if input.Name != nil {
		normalized, err := normalizeName(*input.Name)
		if err != nil {
			return nil, err
		}
		name = &normalized
	}

	tagEntity, err := t.repo.Update(ctx, id, tagsrepo.UpdateInput{
		Name: name,
	})
	if err != nil {
		if errors.Is(err, tagsrepo.ErrNotFound) {
			return nil, apperr.NewNotFoundError("tag not found")
		}
		if isUniqueViolation(err) {
			return nil, apperr.NewConflictError("tag with this name already exists")
		}
		return nil, apperr.NewInternalError("failed to update tag", err)
	}
	slog.InfoContext(ctx, "tag updated", "tag_id", tagEntity.ID)

	return tagEntity, nil
}

func (t *TagService) Delete(ctx context.Context, id uuid.UUID) error {
	err := t.repo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, tagsrepo.ErrNotFound) {
			return apperr.NewNotFoundError("tag not found")
		}
		return apperr.NewInternalError("failed to delete tag", err)
	}
	slog.InfoContext(ctx, "tag deleted", "tag_id", id)

	return nil
}

func normalizeName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	name = strings.TrimLeft(name, "#")
	name = strings.TrimSpace(name)
	name = strings.ToLower(name)

	if name == "" {
		return "", apperr.NewBadRequestError("tag name is required")
	}

	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' {
			continue
		}
		return "", apperr.NewBadRequestError("tag must be a word without spaces (letters, digits, _ or -)")
	}

	return name, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
