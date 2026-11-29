package repo

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"knova/backend/infra/cache"
	"knova/backend/infra/db/postgres"
	"knova/backend/modules/workspace/internal/model"
	"knova/backend/modules/workspace/internal/service"
)

type Cache struct {
	store cache.Cache
	ttl   time.Duration
	txs   *postgres.TxManager
}

var _ service.Cache = (*Cache)(nil)

func NewCache(store cache.Cache, ttl time.Duration, txs *postgres.TxManager) *Cache {
	return &Cache{store: store, ttl: ttl, txs: txs}
}

func cacheKey(id string) string { return "workspace:" + id }

func (c *Cache) Get(ctx context.Context, id string) (model.Workspace, bool) {
	var w model.Workspace
	if c.store == nil || c.txs.InTransaction(ctx) {
		return w, false
	}
	data, err := c.store.Get(ctx, cacheKey(id))
	if err != nil {
		if !errors.Is(err, cache.ErrMiss) {
			slog.WarnContext(ctx, "workspace cache read failed", "error", err)
		}
		return w, false
	}
	if err := json.Unmarshal(data, &w); err != nil || w.WorkspaceID != id {
		slog.WarnContext(ctx, "invalid workspace cache entry", "workspace_id", id)
		return model.Workspace{}, false
	}
	return w, true
}

func (c *Cache) Set(ctx context.Context, w model.Workspace) {
	if c.store == nil || c.ttl <= 0 {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	data, err := json.Marshal(w)
	if err == nil {
		_, err = c.store.SetNX(ctx, cacheKey(w.WorkspaceID), data, c.ttl)
	}
	if err != nil {
		slog.WarnContext(ctx, "workspace cache fill failed", "error", err)
	}
}

func (c *Cache) Delete(ctx context.Context, id string) {
	if c.store == nil {
		return
	}
	c.txs.AfterCommit(ctx, func() {
		// The write may have committed just as the client disconnected.
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		if err := c.store.Delete(cleanup, cacheKey(id)); err != nil {
			slog.WarnContext(cleanup, "workspace cache invalidation failed", "workspace_id", id, "error", err)
		}
	})
}
