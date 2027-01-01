// Package postgres manages the PostgreSQL connection pool.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/lib/pq"

	"board-game-tracker/internal/config"
)

// Open returns a verified pool. Driver errors may contain credentials.
func Open(ctx context.Context, cfg config.Database) (*sql.DB, error) {
	driverCfg, err := connectionConfig(cfg)
	if err != nil {
		return nil, err
	}

	connector, err := pq.NewConnectorConfig(driverCfg)
	if err != nil {
		return nil, errors.New("invalid PostgreSQL connection settings")
	}

	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxIdleTime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		return nil, errors.New("PostgreSQL unavailable, check address, credentials and TLS settings")
	}

	return db, nil
}

func connectionConfig(cfg config.Database) (pq.Config, error) {
	driverCfg, err := pq.NewConfig("")
	if err != nil {
		return pq.Config{}, errors.New("invalid PostgreSQL driver environment")
	}

	driverCfg.Host = cfg.Host
	driverCfg.Port = cfg.Port
	driverCfg.User = cfg.User
	driverCfg.Password = cfg.Password
	driverCfg.Database = cfg.Name
	driverCfg.SSLMode = pq.SSLMode(cfg.SSLMode)
	driverCfg.ConnectTimeout = cfg.ConnectTimeout

	return driverCfg, nil
}
