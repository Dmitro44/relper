package pgx

import (
	"context"
	"errors"

	"github.com/Dmitro44/relper/internal/entities/place"
	"github.com/Dmitro44/relper/internal/repositories/places"
	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var sq = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

var _ places.Repository = (*Pgx)(nil)

type Pgx struct {
	pool *pgxpool.Pool
}

func NewPlacesRepo(pool *pgxpool.Pool) *Pgx {
	return &Pgx{
		pool: pool,
	}
}

func (p *Pgx) Create(ctx context.Context, input places.CreateInput) (*place.Place, error) {
	query := `
insert into places(location_id, name, category, address, phone, website_url, latitude, longitude, description)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9)
returning id, location_id, name, category, address, phone, website_url, latitude, longitude, description, created_at;
`

	rows, err := p.pool.Query(
		ctx, query,
		input.LocationID,
		input.Name,
		input.Category,
		input.Address,
		input.Phone,
		input.WebsiteURL,
		input.Coordinates.Latitude,
		input.Coordinates.Longitude,
		input.Description,
	)
	if err != nil {
		return nil, err
	}

	place, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[place.Place])
	if err != nil {
		return nil, err
	}

	return &place, nil
}

func (p *Pgx) Update(ctx context.Context, id uuid.UUID, input places.UpdateInput) (*place.Place, error) {
	updateBuilder := sq.Update("places").Where(squirrel.Eq{"id": id})

	if input.LocationID != nil {
		updateBuilder = updateBuilder.Set("location_id", input.LocationID)
	}
	if input.Name != nil {
		updateBuilder = updateBuilder.Set("name", input.Name)
	}
	if input.Category != nil {
		updateBuilder = updateBuilder.Set("category", input.Category)
	}
	if input.Address != nil {
		updateBuilder = updateBuilder.Set("address", input.Address)
	}
	if input.Phone != nil {
		updateBuilder = updateBuilder.Set("phone", input.Phone)
	}
	if input.WebsiteURL != nil {
		updateBuilder = updateBuilder.Set("website_url", input.WebsiteURL)
	}
	if input.Coordinates != nil {
		updateBuilder = updateBuilder.
			Set("latitude", input.Coordinates.Latitude).
			Set("longitude", input.Coordinates.Longitude)
	}
	if input.Description != nil {
		updateBuilder = updateBuilder.Set("description", input.Description)
	}
	updateBuilder = updateBuilder.Suffix(`returning id, location_id, name, category, address, phone, website_url, latitude, longitude, description, created_at;`)

	query, args, err := updateBuilder.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	place, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[place.Place])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, places.ErrNotFound
		}
		return nil, err
	}

	return &place, nil
}

func (p *Pgx) GetByID(ctx context.Context, id uuid.UUID) (*place.Place, error) {
	query := `
select id, location_id, name, category, address, phone, website_url, latitude, longitude, description, created_at
from places
where id = $1
`

	rows, err := p.pool.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}

	place, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[place.Place])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, places.ErrNotFound
		}
		return nil, err
	}

	return &place, nil
}

func placeWithRatingSelect() squirrel.SelectBuilder {
	return sq.Select(
		"p.id",
		"p.location_id",
		"p.name",
		"p.category",
		"p.address",
		"p.phone",
		"p.website_url",
		"p.latitude",
		"p.longitude",
		"p.description",
		"p.created_at",
		"coalesce(round(avg(r.stars)::numeric, 1), 0)::float8 as avg_stars",
		"count(r.id)::bigint as votes_count",
		"count(r.id) filter (where r.stars >= 4)::bigint as recommend",
		"count(r.id) filter (where r.stars <= 2)::bigint as not_recommend",
	).
		From("places p").
		LeftJoin("place_ratings r on r.place_id = p.id")
}

func (p *Pgx) GetByIDWithRating(ctx context.Context, id uuid.UUID) (*places.PlaceWithRating, error) {
	query, args, err := placeWithRatingSelect().
		Where(squirrel.Eq{"p.id": id}).
		GroupBy("p.id").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	item, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[places.PlaceWithRating])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, places.ErrNotFound
		}
		return nil, err
	}

	return &item, nil
}

func (p *Pgx) ListByLocation(ctx context.Context, locationID uuid.UUID, category, tag string) ([]places.PlaceWithRating, error) {
	builder := placeWithRatingSelect().
		Where(squirrel.Eq{"p.location_id": locationID}).
		GroupBy("p.id")
	if category != "" {
		builder = builder.Where(squirrel.Eq{"p.category": category})
	}
	if tag != "" {
		builder = builder.Where(`exists (select 1 from places_tags pt join tags t on t.id = pt.tag_id where pt.place_id = p.id and t.name = ?)`, tag)
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowToStructByName[places.PlaceWithRating])
}

func (p *Pgx) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
delete from places
where id = $1
`

	tag, err := p.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return places.ErrNotFound
	}

	return nil
}
