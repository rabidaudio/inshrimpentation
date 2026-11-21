package database

import (
	"database/sql"
	"testing"
)

func GetTestDB(t *testing.T) *DB {
	// This sets up a shared in-memory database, runs all the migrations,
	// and then exposes a transaction per-test which can be rolled back at
	// the end, allowing each test to have a clean instance to work with
	// and run in parallel without effecting each other

	db, err := Init()
	if err != nil {
		t.Fatalf("unable to create database: %v\n", err)
	}

	tx, err := db.db.(*sql.DB).BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatalf("unable to create database: %v\n", err)
	}
	txdb := &DB{db: tx, isTx: true}
	t.Cleanup(func() {
		tx.Rollback()
	})
	return txdb
}
