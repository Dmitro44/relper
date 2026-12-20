package places

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"

	"github.com/Dmitro44/relper/internal/entities/coordinates"
	"github.com/Dmitro44/relper/internal/entities/location"
	"github.com/Dmitro44/relper/internal/entities/place"
	"github.com/Dmitro44/relper/internal/entities/rating"
	"github.com/Dmitro44/relper/internal/entities/tag"
	apperr "github.com/Dmitro44/relper/internal/errors"
	placesrepo "github.com/Dmitro44/relper/internal/repositories/places"
	tagsrepo "github.com/Dmitro44/relper/internal/repositories/tags"
	"github.com/google/uuid"
)

type LocationGetter interface {
	GetByID(ctx context.Context, id uuid.UUID) (*location.Location, error)
}

type TagRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*tag.Tag, error)
	AddToPlace(ctx context.Context, placeID, tagID, userID uuid.UUID) error
	RemoveFromPlace(ctx context.Context, placeID, tagID uuid.UUID) error
	ListByPlaces(ctx context.Context, placeIDs []uuid.UUID) (map[uuid.UUID][]tag.Tag, error)
}

type SortKey string

const (
	SortWilson   SortKey = "wilson"
	SortAvgStars SortKey = "avg_stars"
	SortVotes    SortKey = "votes_count"
	SortName     SortKey = "name"
)

// primary returns 0 when the sort key does not decide the order.
func primary(a, b place.WithRating, key SortKey) int {
	switch key {
	case SortAvgStars:
		return cmp.Compare(b.Rating.AvgStars, a.Rating.AvgStars)
	case SortVotes:
		return cmp.Compare(b.Rating.VotesCount, a.Rating.VotesCount)
	case SortName:
		return strings.Compare(a.Place.Name, b.Place.Name)
	default:
		return cmp.Compare(b.Rating.Wilson, a.Rating.Wilson)
	}
}

type PlaceService struct {
	repo            placesrepo.Repository
	locationservice LocationGetter
	tags            TagRepository
}

func NewPlaceService(repo placesrepo.Repository, locationservice LocationGetter, tags TagRepository) *PlaceService {
	return &PlaceService{
		repo:            repo,
		locationservice: locationservice,
		tags:            tags,
	}
}

type CreateInput struct {
	LocationID  uuid.UUID
	Name        string
	Category    string
	Address     string
	Phone       string
	WebsiteURL  string
	Coordinates coordinates.Coordinates
	Description string
}

type UpdateInput struct {
	LocationID  *uuid.UUID
	Name        *string
	Category    *string
	Address     *string
	Phone       *string
	WebsiteURL  *string
	Coordinates *coordinates.Coordinates
	Description *string
}

func (p *PlaceService) GetByID(ctx context.Context, id uuid.UUID) (*place.Place, error) {
	placeEntity, err := p.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, placesrepo.ErrNotFound) {
			return nil, apperr.NewNotFoundError("place not found")
		}
		return nil, apperr.NewInternalError("failed to get place", err)
	}
	tagsByPlace, err := p.listTagsByPlaces(ctx, []uuid.UUID{placeEntity.ID})
	if err != nil {
		return nil, err
	}
	placeEntity.Tags = nonNilTags(tagsByPlace[placeEntity.ID])

	return placeEntity, nil
}

func (p *PlaceService) ListByLocation(ctx context.Context, locationID uuid.UUID, category, tag string, sortBy SortKey) ([]place.WithRating, error) {
	if _, err := p.locationservice.GetByID(ctx, locationID); err != nil {
		return nil, err
	}

	tag = strings.ToLower(strings.TrimSpace(tag))
	items, err := p.repo.ListByLocation(ctx, locationID, category, tag)
	if err != nil {
		return nil, apperr.NewInternalError("failed to list places", err)
	}

	placeIDs := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		placeIDs = append(placeIDs, item.ID)
	}
	tagsByPlace, err := p.listTagsByPlaces(ctx, placeIDs)
	if err != nil {
		return nil, err
	}

	result := make([]place.WithRating, 0, len(items))
	for _, item := range items {
		wr := toPlaceWithRating(item)
		wr.Tags = nonNilTags(tagsByPlace[wr.ID])
		result = append(result, wr)
	}

	slices.SortFunc(result, func(a, b place.WithRating) int {
		return cmp.Or(
			primary(a, b, sortBy),
			cmp.Compare(b.Rating.VotesCount, a.Rating.VotesCount),
			b.Place.CreatedAt.Compare(a.Place.CreatedAt),
			strings.Compare(a.Place.ID.String(), b.Place.ID.String()),
		)
	})

	return result, nil
}

func (p *PlaceService) GetByIDWithRating(ctx context.Context, id uuid.UUID) (*place.WithRating, error) {
	item, err := p.repo.GetByIDWithRating(ctx, id)
	if err != nil {
		if errors.Is(err, placesrepo.ErrNotFound) {
			return nil, apperr.NewNotFoundError("place not found")
		}
		return nil, apperr.NewInternalError("failed to get place", err)
	}

	result := toPlaceWithRating(*item)
	tagsByPlace, err := p.listTagsByPlaces(ctx, []uuid.UUID{result.ID})
	if err != nil {
		return nil, err
	}
	result.Tags = nonNilTags(tagsByPlace[result.ID])

	return &result, nil
}

func (p *PlaceService) listTagsByPlaces(ctx context.Context, placeIDs []uuid.UUID) (map[uuid.UUID][]tag.Tag, error) {
	tagsByPlace, err := p.tags.ListByPlaces(ctx, placeIDs)
	if err != nil {
		return nil, apperr.NewInternalError("failed to list place tags", err)
	}

	return tagsByPlace, nil
}

func nonNilTags(items []tag.Tag) []tag.Tag {
	if items == nil {
		return []tag.Tag{}
	}

	return items
}

func toPlaceWithRating(item placesrepo.PlaceWithRating) place.WithRating {
	return place.WithRating{
		Place: item.Place,
		Rating: rating.Summary{
			AvgStars:   item.RatingCounts.AvgStars,
			VotesCount: item.RatingCounts.VotesCount,
			Wilson:     rating.Wilson(item.RatingCounts.Recommend, item.RatingCounts.NotRecommend, 1.96),
		},
	}
}

func (p *PlaceService) Create(ctx context.Context, input CreateInput) (*place.Place, error) {
	// check if location id exists
	_, err := p.locationservice.GetByID(ctx, input.LocationID)
	if err != nil {
		return nil, err
	}

	placeEntity, err := p.repo.Create(ctx, placesrepo.CreateInput{
		LocationID:  input.LocationID,
		Name:        input.Name,
		Category:    input.Category,
		Address:     input.Address,
		Phone:       input.Phone,
		WebsiteURL:  input.WebsiteURL,
		Coordinates: input.Coordinates,
		Description: input.Description,
	})
	if err != nil {
		return nil, apperr.NewInternalError("failed to create place", err)
	}
	placeEntity.Tags = []tag.Tag{}
	slog.InfoContext(ctx, "place created", "place_id", placeEntity.ID)

	return placeEntity, nil
}

func (p *PlaceService) Update(ctx context.Context, id uuid.UUID, input UpdateInput) (*place.Place, error) {
	placeEntity, err := p.repo.Update(ctx, id, placesrepo.UpdateInput{
		LocationID:  input.LocationID,
		Name:        input.Name,
		Category:    input.Category,
		Address:     input.Address,
		Phone:       input.Phone,
		WebsiteURL:  input.WebsiteURL,
		Coordinates: input.Coordinates,
		Description: input.Description,
	})
	if err != nil {
		if errors.Is(err, placesrepo.ErrNotFound) {
			return nil, apperr.NewNotFoundError("place not found")
		}
		return nil, apperr.NewInternalError("failed to update place", err)
	}
	tagsByPlace, err := p.listTagsByPlaces(ctx, []uuid.UUID{placeEntity.ID})
	if err != nil {
		return nil, err
	}
	placeEntity.Tags = nonNilTags(tagsByPlace[placeEntity.ID])
	slog.InfoContext(ctx, "place updated", "place_id", placeEntity.ID)

	return placeEntity, nil
}

func (p *PlaceService) Delete(ctx context.Context, id uuid.UUID) error {
	err := p.repo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, placesrepo.ErrNotFound) {
			return apperr.NewNotFoundError("place not found")
		}
		return apperr.NewInternalError("failed to delete place", err)
	}
	slog.InfoContext(ctx, "place deleted", "place_id", id)

	return nil
}

func (p *PlaceService) AddTag(ctx context.Context, placeID, tagID, userID uuid.UUID) ([]tag.Tag, error) {
	if err := p.ensurePlaceAndTag(ctx, placeID, tagID); err != nil {
		return nil, err
	}
	if err := p.tags.AddToPlace(ctx, placeID, tagID, userID); err != nil {
		return nil, apperr.NewInternalError("failed to add tag to place", err)
	}
	tagsByPlace, err := p.listTagsByPlaces(ctx, []uuid.UUID{placeID})
	if err != nil {
		return nil, err
	}
	slog.InfoContext(ctx, "tag added to place", "place_id", placeID, "tag_id", tagID, "user_id", userID)

	return nonNilTags(tagsByPlace[placeID]), nil
}

func (p *PlaceService) RemoveTag(ctx context.Context, placeID, tagID uuid.UUID) error {
	if err := p.ensurePlaceAndTag(ctx, placeID, tagID); err != nil {
		return err
	}
	if err := p.tags.RemoveFromPlace(ctx, placeID, tagID); err != nil {
		return apperr.NewInternalError("failed to remove tag from place", err)
	}
	slog.InfoContext(ctx, "tag removed from place", "place_id", placeID, "tag_id", tagID)

	return nil
}

func (p *PlaceService) ensurePlaceAndTag(ctx context.Context, placeID, tagID uuid.UUID) error {
	if _, err := p.repo.GetByID(ctx, placeID); err != nil {
		if errors.Is(err, placesrepo.ErrNotFound) {
			return apperr.NewNotFoundError("place not found")
		}
		return apperr.NewInternalError("failed to get place", err)
	}
	if _, err := p.tags.GetByID(ctx, tagID); err != nil {
		if errors.Is(err, tagsrepo.ErrNotFound) {
			return apperr.NewNotFoundError("tag not found")
		}
		return apperr.NewInternalError("failed to get tag", err)
	}

	return nil
}
