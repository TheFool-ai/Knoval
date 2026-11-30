package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"knova/backend/modules/workspace/internal/model"
)

type fakeRepository struct {
	workspace model.Workspace
	reads     int
	list      ListOptions
}

func (r *fakeRepository) Create(_ context.Context, w model.Workspace) (model.Workspace, error) {
	r.workspace = w
	return w, nil
}

func (r *fakeRepository) Get(_ context.Context, id string) (model.Workspace, error) {
	r.reads++
	if r.workspace.WorkspaceID != id {
		return model.Workspace{}, model.ErrNotFound
	}
	return r.workspace, nil
}

func (r *fakeRepository) Load(ctx context.Context, id string, onRead func(model.Workspace)) (model.Workspace, error) {
	w, err := r.Get(ctx, id)
	if err == nil {
		onRead(w)
	}
	return w, err
}

func (r *fakeRepository) List(_ context.Context, options ListOptions) ([]model.Workspace, error) {
	r.list = options
	return []model.Workspace{r.workspace}, nil
}

func (r *fakeRepository) Update(ctx context.Context, id string, change func(*model.Workspace) error) (model.Workspace, error) {
	w, err := r.Get(ctx, id)
	if err != nil {
		return model.Workspace{}, err
	}
	if err := change(&w); err != nil {
		return model.Workspace{}, err
	}
	r.workspace = w
	return w, nil
}

type fakeCache struct {
	workspace model.Workspace
	deletes   int
}

func (c *fakeCache) Get(_ context.Context, id string) (model.Workspace, bool) {
	return c.workspace, c.workspace.WorkspaceID == id
}
func (c *fakeCache) Set(_ context.Context, w model.Workspace) { c.workspace = w }
func (c *fakeCache) Delete(_ context.Context, _ string) {
	c.workspace = model.Workspace{}
	c.deletes++
}

type fakeIDs struct{}
func (fakeIDs) NewID() (string, error) { return "ws_01AAAAAAAAAAAAAAAAAAAAAAAA", nil }

func TestWorkspaceLifecycle(t *testing.T) {
	ctx := context.Background()
	repo, cache := &fakeRepository{}, &fakeCache{}
	svc := New(repo, cache, fakeIDs{})
	for _, invalid := range []string{"  ", strings.Repeat("界", 129)} {
		if _, err := svc.Create(ctx, invalid); !errors.Is(err, model.ErrInvalidName) {
			t.Fatalf("invalid name: %v", err)
		}
	}
	w, err := svc.Create(ctx, "  "+strings.Repeat("界", 128)+"  ")
	if err != nil || w.Name != strings.Repeat("界", 128) || w.Status != model.StatusActive || w.Profile != (model.Profile{}) || w.CreatedAt.IsZero() {
		t.Fatalf("create: %+v, %v", w, err)
	}
	id := w.WorkspaceID
	for i := 0; i < 2; i++ {
		if _, err := svc.Get(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	if repo.reads != 1 {
		t.Fatalf("expected one backing read, got %d", repo.reads)
	}
	if w, err = svc.Rename(ctx, id, "  Renamed "); err != nil || w.Name != "Renamed" || cache.deletes != 1 {
		t.Fatalf("rename: %+v, %v, invalidations %d", w, err, cache.deletes)
	}
	if w, err = svc.Get(ctx, id); err != nil || w.Name != "Renamed" {
		t.Fatalf("read after rename: %+v, %v", w, err)
	}
	scope, audience, empty := "scope", "audience", ""
	if _, err := svc.UpdateProfile(ctx, id, model.ProfilePatch{Scope: &scope, Audience: &audience}); err != nil {
		t.Fatal(err)
	}
	if w, err = svc.UpdateProfile(ctx, id, model.ProfilePatch{Scope: &empty}); err != nil || w.Scope != "" || w.Audience != audience {
		t.Fatalf("patch: %+v, %v", w, err)
	}
	for i := 0; i < 2; i++ {
		if w, err = svc.Archive(ctx, id); err != nil || w.Status != model.StatusArchived {
			t.Fatalf("archive: %+v, %v", w, err)
		}
	}
	if _, err := svc.Rename(ctx, id, "blocked"); !errors.Is(err, model.ErrWorkspaceArchived) {
		t.Fatalf("archived rename: %v", err)
	}
	if _, err := svc.UpdateProfile(ctx, id, model.ProfilePatch{}); !errors.Is(err, model.ErrWorkspaceArchived) {
		t.Fatalf("archived patch: %v", err)
	}
	if w, err = svc.Restore(ctx, id); err != nil || w.Status != model.StatusActive {
		t.Fatalf("restore: %+v, %v", w, err)
	}
	if w, err = svc.Rename(ctx, id, "restored"); err != nil || w.Name != "restored" {
		t.Fatalf("rename after restore: %+v, %v", w, err)
	}
	if _, err := svc.Get(ctx, "missing"); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("missing workspace: %v", err)
	}
	if cache.deletes != 7 {
		t.Fatalf("expected seven successful write invalidations, got %d", cache.deletes)
	}
}

func TestListLimit(t *testing.T) {
	tests := []struct {
		name      string
		limit     int32
		wantLimit int32
		wantErr   error
	}{
		{"default", 0, 20, nil},
		{"maximum", 500, 500, nil},
		{"over maximum", 501, 0, model.ErrInvalidList},
		{"negative", -1, 0, model.ErrInvalidList},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{}
			svc := New(repo, nil, nil)
			_, err := svc.List(context.Background(), ListOptions{Limit: tc.limit})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got error %v, want %v", err, tc.wantErr)
			}
			if repo.list.Limit != tc.wantLimit {
				t.Fatalf("got repository limit %d, want %d", repo.list.Limit, tc.wantLimit)
			}
		})
	}
}

func TestIDsAreTimeOrdered(t *testing.T) {
	var ids TimeOrderedIDs
	var prior string
	for range 100 {
		id, err := ids.NewID()
		if err != nil || len(id) != 29 || !strings.HasPrefix(id, "ws_") || id <= prior {
			t.Fatalf("ID %q after %q: %v", id, prior, err)
		}
		prior = id
	}
}
