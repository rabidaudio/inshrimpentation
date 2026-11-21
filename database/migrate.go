package database

import (
	"database/sql"
	"embed"
	"log"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite"

	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations
var migrationsFS embed.FS

func RunMigrations(db *DB) error {
	if db == nil {
		var err error
		db, err = Init()
		if err != nil {
			return err
		}
	}
	driver, err := sqlite.WithInstance(db.db.(*sql.DB), &sqlite.Config{
		MigrationsTable: "_migrations",
	})
	if err != nil {
		return err
	}
	iom, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return err
	}
	m, err := migrate.NewWithInstance("iofs", iom, "sqlite", driver)
	if err != nil {
		return err
	}
	m.Log = migrateLogger{}

	err = m.Up()
	if err == migrate.ErrNoChange {
		log.Printf("migrations: up-to-date")
		return nil
	}
	return err
}

type migrateLogger struct{}

func (_ migrateLogger) Printf(format string, v ...interface{}) {
	log.Printf("migrate:"+format, v...)
}

func (_ migrateLogger) Verbose() bool {
	return false
}
