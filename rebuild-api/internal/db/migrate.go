package db

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	pgxmigrate "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver

	"github.com/HarmonyWay/rebuild-api/migrations"
)

// Migrate applies the embedded migrations that the database does not have yet
// and returns the schema version. A Postgres advisory lock keeps two servers
// starting at once from migrating together.
//
// If a migration fails halfway, the schema is marked dirty and every later
// start fails until it is fixed by hand (see `make migrate-*`).
func Migrate(url string) (version uint, err error) {
	sqlDB, err := sql.Open("pgx", url)
	if err != nil {
		return 0, fmt.Errorf("open database for migrations: %w", err)
	}
	driver, err := pgxmigrate.WithInstance(sqlDB, &pgxmigrate.Config{})
	if err != nil {
		sqlDB.Close()
		return 0, fmt.Errorf("prepare migrations: %w", err)
	}
	source, err := iofs.New(migrations.FS, ".")
	if err != nil {
		driver.Close()
		return 0, fmt.Errorf("read embedded migrations: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", source, "pgx5", driver)
	if err != nil {
		driver.Close()
		return 0, fmt.Errorf("prepare migrations: %w", err)
	}
	defer func() {
		srcErr, dbErr := m.Close() // also closes sqlDB
		if err == nil {
			err = errors.Join(srcErr, dbErr)
		}
	}()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return 0, fmt.Errorf("apply migrations: %w", err)
	}
	version, _, err = m.Version()
	if err != nil {
		return 0, fmt.Errorf("read schema version: %w", err)
	}
	return version, nil
}
