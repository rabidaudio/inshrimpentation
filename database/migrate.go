package database

import (
	"database/sql"
	"embed"
	"log/slog"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/rabidaudio/inshrimpentation/logger"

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
	m.Log = migrateLogger{Logger: logger.Logger()}

	err = m.Up()
	if err == migrate.ErrNoChange {
		m.Log.Printf("migrations: up-to-date")
		return nil
	}
	return err
}

type migrateLogger struct {
	*slog.Logger
}

func (ml migrateLogger) Printf(format string, v ...interface{}) {
	ml.Log(nil, slog.LevelInfo, "migrate:"+format, v...)
}

func (_ migrateLogger) Verbose() bool {
	return false
}
