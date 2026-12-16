// Package db provides access to the PostgreSQL database.
package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	dbsql "grow-together/internal/db/internal"

	_ "github.com/lib/pq"
)

// DB owns the connection pool and the queries that use it.
type DB struct {
	pool    *sql.DB
	queries *dbsql.Queries
}

// Open opens a pool and verifies that PostgreSQL is reachable.
func Open(ctx context.Context, dsn string) (*DB, error) {
	if dsn == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	pool, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	if err := pool.PingContext(ctx); err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return &DB{pool: pool, queries: dbsql.New(pool)}, nil
}

// Close closes the connection pool.
func (d *DB) Close() error {
	return d.pool.Close()
}

// Ping checks the connection to PostgreSQL.
func (d *DB) Ping(ctx context.Context) error {
	return d.pool.PingContext(ctx)
}
