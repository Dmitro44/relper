package pgx

import (
	"context"
	"errors"

	"github.com/Dmitro44/relper/internal/entities/suggestion"
	"github.com/Dmitro44/relper/internal/repositories/suggestions"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	sqlStateSuggestionNotFound   = "RPG01"
	sqlStateSuggestionNotPending = "RPG02"
)

var _ suggestions.Repository = (*Pgx)(nil)

const suggestionColumns = `s.id, s.user_id, u.nickname, s.location_id, s.name, s.category,
	s.address, s.phone, s.website_url, s.description, s.latitude, s.longitude,
	s.status, s.rejection_reason, s.reviewed_by, s.reviewed_at, s.place_id, s.created_at`

const suggestionFrom = `from place_suggestions s join users u on u.id = s.user_id`

type Pgx struct {
	pool *pgxpool.Pool
}

func NewSuggestionsRepo(pool *pgxpool.Pool) *Pgx {
	return &Pgx{pool: pool}
}

func (p *Pgx) Create(ctx context.Context, input suggestions.CreateInput) (*suggestion.Suggestion, error) {
	query := `
insert into place_suggestions(user_id, location_id, name, category, address, phone, website_url, description, latitude, longitude)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
returning id;
`

	var id uuid.UUID
	err := p.pool.QueryRow(
		ctx, query,
		input.UserID,
		input.LocationID,
		input.Name,
		input.Category,
		input.Address,
		input.Phone,
		input.WebsiteURL,
		input.Description,
		input.Coordinates.Latitude,
		input.Coordinates.Longitude,
	).Scan(&id)
	if err != nil {
		return nil, err
	}

	return p.getByID(ctx, id)
}

func (p *Pgx) getByID(ctx context.Context, id uuid.UUID) (*suggestion.Suggestion, error) {
	query := `select ` + suggestionColumns + ` ` + suggestionFrom + ` where s.id = $1`

	rows, err := p.pool.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}

	item, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[suggestion.Suggestion])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, suggestions.ErrNotFound
		}
		return nil, err
	}

	return &item, nil
}

func (p *Pgx) ListMine(ctx context.Context, userID uuid.UUID) ([]suggestion.Suggestion, error) {
	query := `select ` + suggestionColumns + ` ` + suggestionFrom + ` where s.user_id = $1 order by s.created_at desc`

	rows, err := p.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowToStructByName[suggestion.Suggestion])
}

func (p *Pgx) ListByStatus(ctx context.Context, status string) ([]suggestion.Suggestion, error) {
	query := `select ` + suggestionColumns + ` ` + suggestionFrom + ` where s.status = $1 order by s.created_at desc`

	rows, err := p.pool.Query(ctx, query, status)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowToStructByName[suggestion.Suggestion])
}

func (p *Pgx) Approve(ctx context.Context, id, reviewerID uuid.UUID) (*suggestion.Suggestion, error) {
	_, err := p.pool.Exec(ctx, `call approve_place_suggestion($1, $2)`, id, reviewerID)
	if err != nil {
		return nil, mapSuggestionError(err)
	}

	return p.getByID(ctx, id)
}

func (p *Pgx) Reject(ctx context.Context, id, reviewerID uuid.UUID, reason string) (*suggestion.Suggestion, error) {
	_, err := p.pool.Exec(ctx, `call reject_place_suggestion($1, $2, $3)`, id, reviewerID, reason)
	if err != nil {
		return nil, mapSuggestionError(err)
	}

	return p.getByID(ctx, id)
}

func mapSuggestionError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		case sqlStateSuggestionNotFound:
			return suggestions.ErrNotFound
		case sqlStateSuggestionNotPending:
			return suggestions.ErrNotPending
		}
	}
	return err
}
