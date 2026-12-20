package tasks

import (
	"context"
	"errors"
	"testing"

	"github.com/Dmitro44/relper/internal/entities/task"
	apperr "github.com/Dmitro44/relper/internal/errors"
	tasksrepo "github.com/Dmitro44/relper/internal/repositories/tasks"
	"github.com/google/uuid"
)

type fakeRepository struct {
	listByUserItems []task.Task
	listByUserErr   error
	listByUserUser  uuid.UUID
	listByUserDone  *bool
	listByUserCall  bool
}

func (f *fakeRepository) ListByUser(ctx context.Context, userID uuid.UUID, done *bool) ([]task.Task, error) {
	f.listByUserCall = true
	f.listByUserUser = userID
	f.listByUserDone = done
	return f.listByUserItems, f.listByUserErr
}

func (f *fakeRepository) GetByID(ctx context.Context, id uuid.UUID) (*task.Task, error) {
	return nil, nil
}

func (f *fakeRepository) Create(ctx context.Context, input tasksrepo.CreateInput) (*task.Task, error) {
	return nil, nil
}

func (f *fakeRepository) Update(ctx context.Context, id, userID uuid.UUID, admin bool, input tasksrepo.UpdateInput) (*task.Task, error) {
	return nil, nil
}

func (f *fakeRepository) Delete(ctx context.Context, id, userID uuid.UUID, admin bool) error {
	return nil
}

func assertCode(t *testing.T, err error, want apperr.ErrorCode) {
	t.Helper()

	var appErr *apperr.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected *apperr.AppError, got %v", err)
	}
	if appErr.Code != want {
		t.Fatalf("expected code %s, got %s", want, appErr.Code)
	}
}

func TestListByUser(t *testing.T) {
	t.Run("forwards user and filter", func(t *testing.T) {
		userID := uuid.New()
		done := false
		want := []task.Task{{ID: uuid.New(), UserID: userID, Title: "Оформить ВНЖ"}}
		repo := &fakeRepository{listByUserItems: want}
		svc := NewTaskService(repo)

		items, err := svc.ListByUser(context.Background(), userID, &done)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !repo.listByUserCall {
			t.Fatal("expected repository to be called")
		}
		if repo.listByUserUser != userID {
			t.Fatalf("expected user id %s, got %s", userID, repo.listByUserUser)
		}
		if repo.listByUserDone == nil || *repo.listByUserDone != done {
			t.Fatal("expected done filter forwarded")
		}
		if len(items) != 1 || items[0].ID != want[0].ID {
			t.Fatalf("expected %+v, got %+v", want, items)
		}
	})

	t.Run("passes empty filter through", func(t *testing.T) {
		repo := &fakeRepository{}
		svc := NewTaskService(repo)

		if _, err := svc.ListByUser(context.Background(), uuid.New(), nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if repo.listByUserDone != nil {
			t.Fatalf("expected nil done filter, got %v", *repo.listByUserDone)
		}
	})

	t.Run("wraps repository error", func(t *testing.T) {
		repo := &fakeRepository{listByUserErr: errors.New("boom")}
		svc := NewTaskService(repo)

		_, err := svc.ListByUser(context.Background(), uuid.New(), nil)

		assertCode(t, err, apperr.ErrorCodeInternal)
	})
}
