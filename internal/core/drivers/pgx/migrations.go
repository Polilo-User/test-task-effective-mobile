package psql

import (
	"context"
	"database/sql"

	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/pressly/goose/v3"
)

func (d *Driver) Migrate(ctx context.Context, migrationsDir string) error {
	goose.SetDialect("postgres")

	return d.withSQLDB(func(db *sql.DB) error {
		return goose.UpContext(ctx, db, migrationsDir)
	})
}

func (d *Driver) RollbackAll(ctx context.Context, migrationsDir string) error {
	goose.SetDialect("postgres")

	return d.withSQLDB(func(db *sql.DB) error {
		return goose.DownToContext(ctx, db, migrationsDir, 0)
	})
}
