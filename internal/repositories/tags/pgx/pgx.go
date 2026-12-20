package pgx

import (
	"context"
	"errors"

	"github.com/Dmitro44/relper/internal/entities/tag"
	"github.com/Dmitro44/relper/internal/repositories/tags"
	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var sq = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

var _ tags.Repository = (*Pgx)(nil)

type Pgx struct {
	pool *pgxpool.Pool
}

func NewTagsRepo(pool *pgxpool.Pool) *Pgx {
	return &Pgx{
		pool: pool,
	}
}

func (p *Pgx) GetByID(ctx context.Context, id uuid.UUID) (*tag.Tag, error) {
	query := `
select id, name, slug, created_at
from tags
where id = $1
`

	rows, err := p.pool.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}

	tag, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[tag.Tag])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, tags.ErrNotFound
		}
		return nil, err
	}

	return &tag, nil
}

func (p *Pgx) List(ctx context.Context) ([]tag.Tag, error) {
	query := `
select id, name, slug, created_at
from tags
order by name, id
`

	rows, err := p.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[tag.Tag])
	if err != nil {
		return nil, err
	}

	return items, nil
}

func (p *Pgx) Create(ctx context.Context, input tags.CreateInput) (*tag.Tag, error) {
	query := `
insert into tags(name, slug)
values ($1, $2)
returning id, name, slug, created_at;
`

	rows, err := p.pool.Query(
		ctx, query,
		input.Name,
		input.Slug,
	)
	if err != nil {
		return nil, err
	}

	tag, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[tag.Tag])
	if err != nil {
		return nil, err
	}

	return &tag, nil
}

func (p *Pgx) Update(ctx context.Context, id uuid.UUID, input tags.UpdateInput) (*tag.Tag, error) {
	updateBuilder := sq.Update("tags").Where(squirrel.Eq{"id": id})

	if input.Name != nil {
		updateBuilder = updateBuilder.Set("name", input.Name)
	}
	if input.Slug != nil {
		updateBuilder = updateBuilder.Set("slug", input.Slug)
	}

	updateBuilder = updateBuilder.Suffix(`returning id, name, slug, created_at;`)

	query, args, err := updateBuilder.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	tag, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[tag.Tag])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, tags.ErrNotFound
		}
		return nil, err
	}

	return &tag, nil
}

func (p *Pgx) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
delete from tags
where id = $1
`

	tag, err := p.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return tags.ErrNotFound
	}

	return nil
}

func (p *Pgx) AddToPlace(ctx context.Context, placeID, tagID, userID uuid.UUID) error {
	query := `
insert into places_tags(place_id, tag_id, user_id)
values ($1, $2, $3)
on conflict (place_id, tag_id, user_id) do nothing
`

	_, err := p.pool.Exec(ctx, query, placeID, tagID, userID)
	return err
}

func (p *Pgx) RemoveFromPlace(ctx context.Context, placeID, tagID uuid.UUID) error {
	query := `
delete from places_tags
where place_id = $1 and tag_id = $2
`

	_, err := p.pool.Exec(ctx, query, placeID, tagID)
	return err
}

func (p *Pgx) ListByPlaces(ctx context.Context, placeIDs []uuid.UUID) (map[uuid.UUID][]tag.Tag, error) {
	result := make(map[uuid.UUID][]tag.Tag, len(placeIDs))
	if len(placeIDs) == 0 {
		return result, nil
	}

	query := `
select distinct pt.place_id, t.id, t.name, t.slug, t.created_at
from places_tags pt
join tags t on t.id = pt.tag_id
where pt.place_id = any($1)
order by pt.place_id, t.name, t.id
`

	rows, err := p.pool.Query(ctx, query, placeIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			placeID uuid.UUID
			t       tag.Tag
		)
		if err := rows.Scan(&placeID, &t.ID, &t.Name, &t.Slug, &t.CreatedAt); err != nil {
			return nil, err
		}
		result[placeID] = append(result[placeID], t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
