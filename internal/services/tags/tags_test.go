package tags

import (
	"context"
	"errors"
	"testing"

	"github.com/Dmitro44/relper/internal/entities/tag"
	apperr "github.com/Dmitro44/relper/internal/errors"
	tagsrepo "github.com/Dmitro44/relper/internal/repositories/tags"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type fakeRepo struct {
	list     []tag.Tag
	listErr  error
	listCall int

	createInput tagsrepo.CreateInput
	createErr   error

	updateID    uuid.UUID
	updateInput tagsrepo.UpdateInput
	updateErr   error

	getByID    *tag.Tag
	getByIDErr error

	deleteID  uuid.UUID
	deleteErr error
}

func (f *fakeRepo) GetByID(ctx context.Context, id uuid.UUID) (*tag.Tag, error) {
	if f.getByIDErr != nil {
		return nil, f.getByIDErr
	}
	if f.getByID != nil {
		return f.getByID, nil
	}
	return &tag.Tag{ID: id, Name: "tag"}, nil
}

func (f *fakeRepo) List(ctx context.Context) ([]tag.Tag, error) {
	f.listCall++
	return f.list, f.listErr
}

func (f *fakeRepo) Create(ctx context.Context, input tagsrepo.CreateInput) (*tag.Tag, error) {
	f.createInput = input
	if f.createErr != nil {
		return nil, f.createErr
	}
	return &tag.Tag{ID: uuid.New(), Name: input.Name}, nil
}

func (f *fakeRepo) Update(ctx context.Context, id uuid.UUID, input tagsrepo.UpdateInput) (*tag.Tag, error) {
	f.updateID = id
	f.updateInput = input
	if f.updateErr != nil {
		return nil, f.updateErr
	}
	return &tag.Tag{ID: id, Name: "updated"}, nil
}

func (f *fakeRepo) Delete(ctx context.Context, id uuid.UUID) error {
	f.deleteID = id
	return f.deleteErr
}

func (f *fakeRepo) AddToPlace(ctx context.Context, placeID, tagID, userID uuid.UUID) error {
	return nil
}

func (f *fakeRepo) RemoveFromPlace(ctx context.Context, placeID, tagID uuid.UUID) error {
	return nil
}

func (f *fakeRepo) ListByPlaces(ctx context.Context, placeIDs []uuid.UUID) (map[uuid.UUID][]tag.Tag, error) {
	return map[uuid.UUID][]tag.Tag{}, nil
}

func assertErrorCode(t *testing.T, err error, want apperr.ErrorCode) {
	t.Helper()

	var appErr *apperr.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected *apperr.AppError, got %v", err)
	}
	if appErr.Code != want {
		t.Fatalf("expected code %s, got %s", want, appErr.Code)
	}
}

func TestList(t *testing.T) {
	t.Run("returns tags", func(t *testing.T) {
		want := []tag.Tag{
			{ID: uuid.New(), Name: "Кофе"},
			{ID: uuid.New(), Name: "Парк"},
		}
		repo := &fakeRepo{list: want}
		svc := NewTagService(repo)

		got, err := svc.List(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if repo.listCall != 1 {
			t.Fatalf("expected 1 list call, got %d", repo.listCall)
		}
		if len(got) != len(want) || got[0].ID != want[0].ID || got[1].Name != "Парк" {
			t.Fatalf("unexpected tags: %+v", got)
		}
	})

	t.Run("repository error", func(t *testing.T) {
		svc := NewTagService(&fakeRepo{listErr: errors.New("boom")})

		_, err := svc.List(context.Background())

		assertErrorCode(t, err, apperr.ErrorCodeInternal)
	})
}

func TestCreate(t *testing.T) {
	t.Run("normalizes and creates tag", func(t *testing.T) {
		repo := &fakeRepo{}
		svc := NewTagService(repo)

		got, err := svc.Create(context.Background(), CreateInput{Name: " #Кофе "})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if repo.createInput.Name != "кофе" {
			t.Fatalf("unexpected create input: %+v", repo.createInput)
		}
		if got == nil || got.Name != "кофе" {
			t.Fatalf("unexpected tag: %+v", got)
		}
	})

	t.Run("normalization cases", func(t *testing.T) {
		cases := []struct {
			name  string
			input string
			want  string
		}{
			{name: "strips spaces and hashes", input: "#Кофе ", want: "кофе"},
			{name: "strips leading space and hash", input: " #tea", want: "tea"},
			{name: "strips multiple hashes", input: "##Coffee-2", want: "coffee-2"},
			{name: "keeps underscore", input: " ТЕГ_1 ", want: "тег_1"},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				repo := &fakeRepo{}
				svc := NewTagService(repo)

				got, err := svc.Create(context.Background(), CreateInput{Name: tc.input})
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if repo.createInput.Name != tc.want || got.Name != tc.want {
					t.Fatalf("expected %q, got input=%q tag=%q", tc.want, repo.createInput.Name, got.Name)
				}
			})
		}
	})

	t.Run("rejects empty and invalid names", func(t *testing.T) {
		cases := []struct {
			name  string
			input string
		}{
			{name: "empty", input: ""},
			{name: "spaces", input: "   "},
			{name: "hash only", input: "#"},
			{name: "hashes only", input: " ### "},
			{name: "two words", input: "два слова"},
			{name: "invalid char", input: "кофе!"},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				svc := NewTagService(&fakeRepo{})

				_, err := svc.Create(context.Background(), CreateInput{Name: tc.input})

				assertErrorCode(t, err, apperr.ErrorCodeBadRequest)
			})
		}
	})

	t.Run("duplicate name returns conflict", func(t *testing.T) {
		repo := &fakeRepo{createErr: &pgconn.PgError{Code: "23505"}}
		svc := NewTagService(repo)

		_, err := svc.Create(context.Background(), CreateInput{Name: "Кофе"})

		assertErrorCode(t, err, apperr.ErrorCodeConflict)
	})

	t.Run("other error is internal", func(t *testing.T) {
		repo := &fakeRepo{createErr: errors.New("boom")}
		svc := NewTagService(repo)

		_, err := svc.Create(context.Background(), CreateInput{Name: "Кофе"})

		assertErrorCode(t, err, apperr.ErrorCodeInternal)
	})
}

func TestUpdate(t *testing.T) {
	t.Run("normalizes name", func(t *testing.T) {
		repo := &fakeRepo{}
		svc := NewTagService(repo)

		_, err := svc.Update(context.Background(), uuid.New(), UpdateInput{Name: new(" #Kiwi ")})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if repo.updateInput.Name == nil || *repo.updateInput.Name != "kiwi" {
			t.Fatalf("unexpected update input: %+v", repo.updateInput)
		}
	})

	t.Run("rejects invalid name", func(t *testing.T) {
		svc := NewTagService(&fakeRepo{})

		_, err := svc.Update(context.Background(), uuid.New(), UpdateInput{Name: new("два слова")})

		assertErrorCode(t, err, apperr.ErrorCodeBadRequest)
	})

	t.Run("duplicate name returns conflict", func(t *testing.T) {
		repo := &fakeRepo{updateErr: &pgconn.PgError{Code: "23505"}}
		svc := NewTagService(repo)

		_, err := svc.Update(context.Background(), uuid.New(), UpdateInput{Name: new("dup")})

		assertErrorCode(t, err, apperr.ErrorCodeConflict)
	})

	t.Run("not found", func(t *testing.T) {
		repo := &fakeRepo{updateErr: tagsrepo.ErrNotFound}
		svc := NewTagService(repo)

		_, err := svc.Update(context.Background(), uuid.New(), UpdateInput{})

		assertErrorCode(t, err, apperr.ErrorCodeNotFound)
	})
}

func TestGetByID(t *testing.T) {
	t.Run("not found", func(t *testing.T) {
		svc := NewTagService(&fakeRepo{getByIDErr: tagsrepo.ErrNotFound})

		_, err := svc.GetByID(context.Background(), uuid.New())

		assertErrorCode(t, err, apperr.ErrorCodeNotFound)
	})
}
