package places

import (
	"context"
	"net/http"

	"github.com/Dmitro44/relper/internal/auth"
	"github.com/Dmitro44/relper/internal/entities/coordinates"
	"github.com/Dmitro44/relper/internal/errors"
	"github.com/Dmitro44/relper/internal/handlers/httperr"
	placesvc "github.com/Dmitro44/relper/internal/services/places"
	"github.com/danielgtaylor/huma/v2"
)

type PlaceHandler struct {
	svc *placesvc.PlaceService
}

func NewPlaceHandler(svc *placesvc.PlaceService) *PlaceHandler {
	return &PlaceHandler{
		svc: svc,
	}
}

func (h *PlaceHandler) Register(public, protected, admin huma.API) {
	huma.Register(public, huma.Operation{
		OperationID:   "get-place",
		Method:        http.MethodGet,
		Path:          "/places/{id}",
		Summary:       "Get a place",
		Tags:          []string{"Places"},
		DefaultStatus: http.StatusOK,
	}, h.HandleGetByID)

	huma.Register(public, huma.Operation{
		OperationID:   "list-location-places",
		Method:        http.MethodGet,
		Path:          "/locations/{id}/places",
		Summary:       "List places in a location",
		Tags:          []string{"Places"},
		DefaultStatus: http.StatusOK,
	}, h.HandleListByLocation)

	huma.Register(admin, huma.Operation{
		OperationID:   "update-place",
		Method:        http.MethodPatch,
		Path:          "/places/{id}",
		Summary:       "Update a place",
		Tags:          []string{"Places"},
		DefaultStatus: http.StatusOK,
	}, h.HandleUpdate)

	huma.Register(admin, huma.Operation{
		OperationID:   "delete-place",
		Method:        http.MethodDelete,
		Path:          "/places/{id}",
		Summary:       "Delete a place",
		Tags:          []string{"Places"},
		DefaultStatus: http.StatusNoContent,
	}, h.HandleDelete)

	huma.Register(admin, huma.Operation{
		OperationID:   "create-place",
		Method:        http.MethodPost,
		Path:          "/places",
		Summary:       "Create a place",
		Tags:          []string{"Places"},
		DefaultStatus: http.StatusCreated,
	}, h.HandleCreate)

	huma.Register(protected, huma.Operation{
		OperationID:   "add-place-tag",
		Method:        http.MethodPost,
		Path:          "/places/{id}/tags",
		Summary:       "Add a tag to a place",
		Tags:          []string{"Places"},
		DefaultStatus: http.StatusOK,
	}, h.HandleAddTag)

	huma.Register(protected, huma.Operation{
		OperationID:   "remove-place-tag",
		Method:        http.MethodDelete,
		Path:          "/places/{id}/tags/{tag_id}",
		Summary:       "Remove a tag from a place",
		Tags:          []string{"Places"},
		DefaultStatus: http.StatusNoContent,
	}, h.HandleRemoveTag)
}

func (h *PlaceHandler) HandleGetByID(ctx context.Context, in *GetPlaceRequest) (*PlaceWithRatingResponse, error) {
	p, err := h.svc.GetByIDWithRating(ctx, in.ID)
	if err != nil {
		return nil, httperr.Map(err)
	}

	return &PlaceWithRatingResponse{Body: toPlaceWithRatingItem(*p)}, nil
}

func (h *PlaceHandler) HandleListByLocation(ctx context.Context, in *ListPlacesRequest) (*ListPlacesResponse, error) {
	items, err := h.svc.ListByLocation(ctx, in.ID, in.Category, in.Tag, placesvc.SortKey(in.Sort))
	if err != nil {
		return nil, httperr.Map(err)
	}

	return &ListPlacesResponse{Body: toPlaceWithRatingItems(items)}, nil
}

func (h *PlaceHandler) HandleCreate(ctx context.Context, in *CreatePlaceRequest) (*PlaceResponse, error) {
	createInput := placesvc.CreateInput{
		LocationID: in.Body.LocationID,
		Name:       in.Body.Name,
		Category:   in.Body.Category,
		Address:    in.Body.Address,
		Phone:      in.Body.Phone,
		WebsiteURL: in.Body.WebsiteURL,
		Coordinates: coordinates.Coordinates{
			Latitude:  in.Body.Coordinates.Latitude,
			Longitude: in.Body.Coordinates.Longitude,
		},
		Description: in.Body.Description,
	}
	p, err := h.svc.Create(ctx, createInput)
	if err != nil {
		return nil, httperr.Map(err)
	}

	return &PlaceResponse{Body: toPlaceItem(*p)}, nil
}

func (h *PlaceHandler) HandleUpdate(ctx context.Context, in *UpdatePlaceRequest) (*PlaceResponse, error) {
	updateInput := placesvc.UpdateInput{
		LocationID:  in.Body.LocationID,
		Name:        in.Body.Name,
		Category:    in.Body.Category,
		Address:     in.Body.Address,
		Phone:       in.Body.Phone,
		WebsiteURL:  in.Body.WebsiteURL,
		Description: in.Body.Description,
	}
	if in.Body.Coordinates != nil {
		updateInput.Coordinates = &coordinates.Coordinates{
			Latitude:  in.Body.Coordinates.Latitude,
			Longitude: in.Body.Coordinates.Longitude,
		}
	}

	p, err := h.svc.Update(ctx, in.ID, updateInput)
	if err != nil {
		return nil, httperr.Map(err)
	}

	return &PlaceResponse{Body: toPlaceItem(*p)}, nil
}

func (h *PlaceHandler) HandleDelete(ctx context.Context, in *DeletePlaceRequest) (*struct{}, error) {
	err := h.svc.Delete(ctx, in.ID)
	if err != nil {
		return nil, httperr.Map(err)
	}

	return nil, nil
}

func (h *PlaceHandler) HandleAddTag(ctx context.Context, in *AddPlaceTagRequest) (*PlaceTagsResponse, error) {
	userID, ok := auth.UserID(ctx)
	if !ok {
		return nil, httperr.Map(errors.NewUnauthorizedError("invalid user id from context"))
	}

	tags, err := h.svc.AddTag(ctx, in.ID, in.Body.TagID, userID)
	if err != nil {
		return nil, httperr.Map(err)
	}

	response := &PlaceTagsResponse{}
	response.Body.Tags = toTagItems(tags)
	return response, nil
}

func (h *PlaceHandler) HandleRemoveTag(ctx context.Context, in *RemovePlaceTagRequest) (*struct{}, error) {
	if err := h.svc.RemoveTag(ctx, in.ID, in.TagID); err != nil {
		return nil, httperr.Map(err)
	}

	return nil, nil
}
