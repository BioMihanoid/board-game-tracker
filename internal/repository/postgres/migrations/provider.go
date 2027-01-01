// Package migrations embeds the PostgreSQL schema history.
package migrations

import (
	"database/sql"
	"embed"
	"fmt"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

//go:embed *.sql
var files embed.FS

// New serializes migration runs using a PostgreSQL session lock.
func New(db *sql.DB) (*goose.Provider, error) {
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return nil, fmt.Errorf("initialize migration lock: %w", err)
	}

	return goose.NewProvider(goose.DialectPostgres, db, files, goose.WithSessionLocker(locker))
}
