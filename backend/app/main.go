package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	httpapi "knova/backend/app/http"
	"knova/backend/app/orchestrator"
	"knova/backend/infra/cache"
	"knova/backend/infra/cache/memory"
	"knova/backend/infra/cache/redis"
	"knova/backend/infra/config"
	"knova/backend/infra/db/postgres"
	"knova/backend/infra/logging"
	"knova/backend/modules/workspace/api"
)

func main() {
	mode := flag.String("mode", "all", "runtime mode: all, api, or worker")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *mode); err != nil {
		slog.Error("Knova stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, mode string) error {
	switch mode {
	case "all", "api", "worker":
	default:
		return fmt.Errorf("invalid mode %q (expected all, api, or worker)", mode)
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger, err := logging.New(os.Stderr, cfg.Log.Format, cfg.Log.Level)
	if err != nil {
		return err
	}
	slog.SetDefault(logger)

	startup, cancelStartup := context.WithTimeout(ctx, time.Minute)
	defer cancelStartup()
	pool, err := postgres.NewPool(startup, postgres.PoolConfig{
		DSN: cfg.Database.DSN, MinConns: cfg.Database.MinConns, MaxConns: cfg.Database.MaxConns,
		MaxConnLifetime: cfg.Database.MaxConnLifetime,
	})
	if err != nil {
		return err
	}
	defer pool.Close()

	if cfg.Database.AutoMigrate {
		if err := postgres.Migrate(startup, pool, cfg.Database.MigrationsDir); err != nil {
			return err
		}
	}

	var store cache.Cache
	switch cfg.Cache.Driver {
	case "redis":
		remote := redis.New(cfg.Cache.Addr, cfg.Cache.Password, cfg.Cache.DB)
		defer remote.Close()
		if err := remote.Ping(startup); err != nil {
			return fmt.Errorf("ping Redis: %w", err)
		}
		store = remote
	default:
		store = memory.New()
	}
	cancelStartup()

	txs := postgres.NewTxManager(pool)
	workspaces := orchestrator.NewWorkspace(api.NewService(pool, txs, store, cfg.Cache.DefaultTTL))
	if mode == "worker" {
		logger.InfoContext(ctx, "Knova worker mode ready")
		<-ctx.Done()
		return nil
	}

	gin.SetMode(cfg.Server.GinMode)
	server := &http.Server{
		Addr: cfg.Server.Addr,
		Handler: httpapi.NewRouter(workspaces, logger),
		ReadTimeout: cfg.Server.ReadTimeout,
		ReadHeaderTimeout: cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout: time.Minute,
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen for HTTP: %w", err)
	}
	defer listener.Close()
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	logger.InfoContext(ctx, "Knova HTTP server ready", "addr", listener.Addr().String(), "mode", mode)

	select {
	case err := <-served:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
		return nil
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			return errors.Join(fmt.Errorf("shut down HTTP: %w", err), server.Close())
		}
		return nil
	}
}
