package psql

import (
	"context"
	"database/sql"
	"time"

	"github.com/Polilo-User/test-task-effective-mobile/internal/core/errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

const (
	ErrConnect = errors.Error("failed to connect to postgres db")
	ErrClose   = errors.Error("failed to close postgres db connection")
)

type Driver struct {
	dsn string
	Db  *pgxpool.Pool
}

func New(dsn string) *Driver {
	return &Driver{
		dsn: dsn,
	}
}

func (d *Driver) Connect(ctx context.Context) error {
	config, err := pgxpool.ParseConfig(d.dsn)
	if err != nil {
		return ErrConnect.Wrap(err)
	}

	config.MaxConns = 50
	config.MinConns = 5
	config.MaxConnLifetime = time.Hour
	config.HealthCheckPeriod = 30 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return ErrConnect.Wrap(err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return ErrConnect.Wrap(err)
	}

	d.Db = pool
	return nil
}

func (d *Driver) Close(ctx context.Context) error {
	if d.Db != nil {
		d.Db.Close()
	}
	return nil
}

func (d *Driver) Pool() *pgxpool.Pool {
	return d.Db
}

func (d *Driver) withSQLDB(fn func(*sql.DB) error) error {
	sqlDB := stdlib.OpenDBFromPool(d.Db)
	defer sqlDB.Close()

	return fn(sqlDB)
}
