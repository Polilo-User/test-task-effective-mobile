package main

import (
	"context"
	"fmt"

	"github.com/Polilo-User/test-task-effective-mobile/internal/config"
	"github.com/Polilo-User/test-task-effective-mobile/internal/core/app"
	psql "github.com/Polilo-User/test-task-effective-mobile/internal/core/drivers/pgx"
	"github.com/Polilo-User/test-task-effective-mobile/internal/core/listeners/http"
	"github.com/Polilo-User/test-task-effective-mobile/internal/core/logging"
	"github.com/Polilo-User/test-task-effective-mobile/internal/service/subs"
	subsStore "github.com/Polilo-User/test-task-effective-mobile/internal/service/subs/store"
	httptransport "github.com/Polilo-User/test-task-effective-mobile/internal/transport/http"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/cenkalti/backoff/v4"
	"go.uber.org/zap"
)

var DEBUG = true

func main() {
	app.Start(appStart)
}

func appStart(ctx context.Context, a *app.App) ([]app.Listener, error) {
	cfg, err := config.Load(ctx, DEBUG)
	if err != nil {
		logging.From(ctx).Error("failed to load config", zap.Error(err))
		return nil, err
	}

	db, err := initDatabase(ctx, cfg, a)
	if err != nil {
		logging.From(ctx).Error("failed to init database", zap.Error(err))
		return nil, err
	}

	if err := migrateDatabase(db); err != nil {
		logging.From(ctx).Error("failed to migrate database", zap.Error(err))
		return nil, err
	}
	a.OnShutdown(func() {
		rollbackMigrations(db)
	})

	subDb := subsStore.New(db.Pool())
	subsService := subs.New(subDb)

	httpServer := httptransport.New(subsService, db)

	h, err := http.New(httpServer, cfg.HTTPPort)
	if err != nil {
		logging.From(ctx).Error("failed to initialize http listener", zap.Error(err))
		return nil, err
	}

	return []app.Listener{
		h,
	}, nil
}

func initDatabase(ctx context.Context, cfg *config.Config, a *app.App) (*psql.Driver, error) {
	driver := psql.New(cfg.PostgresDSN)

	err := backoff.Retry(func() error {
		return driver.Connect(ctx)
	}, backoff.NewExponentialBackOff())

	if err != nil {
		return nil, err
	}

	a.OnShutdown(func() {
		logging.From(ctx).Info("shutting down db connection")

		if err := driver.Close(ctx); err != nil {
			logging.From(ctx).Error("failed to close db connection", zap.Error(err))
		}
	})

	return driver, nil
}

func migrateDatabase(driver *psql.Driver) error {
	db := stdlib.OpenDBFromPool(driver.Db)

	if err := goose.Up(db, "./migrations"); err != nil {
		return fmt.Errorf("migrateDatabase: %w", err)
	}

	return nil
}

func rollbackMigrations(driver *psql.Driver) error {
	db := stdlib.OpenDBFromPool(driver.Db)

	if err := goose.DownTo(db, "./migrations", 0); err != nil {
		return fmt.Errorf("rollbackMigrations: %w", err)
	}

	return nil
}
