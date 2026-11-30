//go:build integration

package tests

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"knova/backend/infra/cache"
	"knova/backend/infra/cache/memory"
	"knova/backend/infra/db/postgres"
	"knova/backend/modules/workspace/api"
)

func TestWorkspacePersistence(t *testing.T) {
	dsn := os.Getenv("KNOVA_TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("set KNOVA_TEST_DATABASE_DSN to a PostgreSQL test database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool := isolatedPool(t, ctx, dsn)
	if err := postgres.Migrate(ctx, pool, "../../contracts/sql"); err != nil {
		t.Fatal(err)
	}
	store := memory.New()
	txs := postgres.NewTxManager(pool)
	svc := api.NewService(txs, store, time.Minute)

	w, err := svc.Create(ctx, api.CreateInput{Name: " First "})
	if err != nil || w.Name != "First" || w.Status != api.StatusActive || w.Profile != (api.Profile{}) {
		t.Fatalf("create: %+v, %v", w, err)
	}
	id := w.WorkspaceID
	const countProfiles = "SELECT count(*) FROM workspace_profiles WHERE workspace_id = $1"
	var profiles int
	if err := pool.QueryRow(ctx, countProfiles, id).Scan(&profiles); err != nil || profiles != 0 {
		t.Fatalf("profile rows after create: %d, %v", profiles, err)
	}
	if items, err := svc.List(ctx, api.ListInput{}); err != nil || len(items) != 1 || items[0] != w {
		t.Fatalf("list before profile creation: %+v, %v", items, err)
	}
	withoutProfile, err := svc.Create(ctx, api.CreateInput{Name: "First"})
	if err != nil {
		t.Fatalf("duplicate name: %v", err)
	}
	if got, err := svc.Get(ctx, id); err != nil || got != w {
		t.Fatalf("joined detail: %+v, %v", got, err)
	}
	key := "workspace:" + id
	if _, err := store.Get(ctx, key); err != nil {
		t.Fatalf("detail was not cached: %v", err)
	}
	objective, audience, empty := "Objective", "Audience", ""
	if patched, err := svc.UpdateProfile(ctx, id, api.UpdateProfileInput{Objective: &objective, Audience: &audience}); err != nil ||
		patched.Profile != (api.Profile{Objective: objective, Audience: audience}) || !patched.UpdatedAt.After(w.UpdatedAt) {
		t.Fatalf("patch: %+v, %v", patched, err)
	}
	if err := pool.QueryRow(ctx, countProfiles, id).Scan(&profiles); err != nil || profiles != 1 {
		t.Fatalf("profile rows after first patch: %d, %v", profiles, err)
	}
	if _, err := store.Get(ctx, key); !errors.Is(err, cache.ErrMiss) {
		t.Fatalf("patch did not evict cached detail: %v", err)
	}
	if patched, err := svc.UpdateProfile(ctx, id, api.UpdateProfileInput{Objective: &empty}); err != nil ||
		patched.Profile.Objective != "" || patched.Profile.Audience != audience {
		t.Fatalf("partial patch: %+v, %v", patched, err)
	}
	if archived, err := svc.Archive(ctx, id); err != nil || archived.Status != api.StatusArchived {
		t.Fatalf("archive: %+v, %v", archived, err)
	}
	if _, err := svc.Rename(ctx, id, "blocked"); !errors.Is(err, api.ErrWorkspaceArchived) {
		t.Fatalf("archived rename: %v", err)
	}
	if _, err := svc.UpdateProfile(ctx, id, api.UpdateProfileInput{Objective: &objective}); !errors.Is(err, api.ErrWorkspaceArchived) {
		t.Fatalf("archived patch: %v", err)
	}
	if items, err := svc.List(ctx, api.ListInput{Status: api.StatusArchived, Limit: 1}); err != nil ||
		len(items) != 1 || items[0].WorkspaceID != id || items[0].Profile.Audience != audience {
		t.Fatalf("filtered joined list: %+v, %v", items, err)
	}
	if restored, err := svc.Restore(ctx, id); err != nil || restored.Status != api.StatusActive {
		t.Fatalf("restore: %+v, %v", restored, err)
	}
	if renamed, err := svc.Rename(ctx, id, "Restored"); err != nil || renamed.Name != "Restored" {
		t.Fatalf("rename after restore: %+v, %v", renamed, err)
	}

	if _, err := svc.Get(ctx, id); err != nil {
		t.Fatal(err)
	}
	abort := errors.New("abort outer transaction")
	if err := txs.WithinTx(ctx, func(tx context.Context) error {
		if _, err := svc.Rename(tx, id, "Uncommitted"); err != nil {
			return err
		}
		got, err := svc.Get(tx, id)
		if err != nil {
			return err
		}
		if got.Name != "Uncommitted" {
			return errors.New("transactional read served a cached snapshot")
		}
		return abort
	}); !errors.Is(err, abort) {
		t.Fatalf("outer transaction: %v", err)
	}
	if _, err := store.Get(ctx, key); err != nil {
		t.Fatalf("rollback evicted a committed snapshot: %v", err)
	}
	if got, err := svc.Get(ctx, id); err != nil || got.Name != "Restored" {
		t.Fatalf("read after rollback: %+v, %v", got, err)
	}
	if err := txs.WithinTx(ctx, func(tx context.Context) error {
		_, err := svc.Rename(tx, id, "Committed")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(ctx, key); !errors.Is(err, cache.ErrMiss) {
		t.Fatalf("outer commit did not evict cached detail: %v", err)
	}

	// Reject the first profile upsert after the workspace timestamp has been touched.
	if _, err := pool.Exec(ctx, "ALTER TABLE workspace_profiles ADD CONSTRAINT test_objective_required CHECK (objective <> '') NOT VALID"); err != nil {
		t.Fatal(err)
	}
	_, err = svc.UpdateProfile(ctx, withoutProfile.WorkspaceID, api.UpdateProfileInput{Audience: &audience})
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != "test_objective_required" {
		t.Fatalf("expected profile check constraint violation, got %v", err)
	}
	var updatedAt time.Time
	if err := pool.QueryRow(ctx, "SELECT updated_at FROM workspaces WHERE workspace_id = $1", withoutProfile.WorkspaceID).Scan(&updatedAt); err != nil ||
		!updatedAt.Equal(withoutProfile.UpdatedAt) {
		t.Fatalf("workspace timestamp after rollback: got %v, want %v, error %v", updatedAt, withoutProfile.UpdatedAt, err)
	}
	if err := pool.QueryRow(ctx, countProfiles, withoutProfile.WorkspaceID).Scan(&profiles); err != nil || profiles != 0 {
		t.Fatalf("profile rows after rollback: %d, %v", profiles, err)
	}
}

func isolatedPool(t *testing.T, ctx context.Context, dsn string) *pgxpool.Pool {
	t.Helper()
	admin, err := postgres.NewPool(ctx, postgres.PoolConfig{DSN: dsn, MaxConns: 2, MaxConnLifetime: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	var entropy [12]byte
	if _, err := rand.Read(entropy[:]); err != nil {
		t.Fatal(err)
	}
	schema := "knova_test_" + hex.EncodeToString(entropy[:])
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.Exec(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("drop integration schema: %v", err)
		}
	})
	settings := admin.Config()
	settings.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, settings)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}
