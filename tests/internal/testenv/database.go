//go:build integration

// Package testenv provides shared setup and HTTP helpers for integration tests.
package testenv

import (
	"context"
	"net/url"
	"oomly/internal/db"
	"oomly/migrations"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// NewDatabase applies the real migrations in a unique schema. It never uses
// DATABASE_URL or removes tables from an existing application schema.
func NewDatabase(t *testing.T) *db.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	u, err := url.Parse(dsn)
	require.NoError(t, err)
	require.Contains(t, []string{"postgres", "postgresql"}, u.Scheme, "TEST_DATABASE_URL must be a PostgreSQL URL")

	setupCtx, cancelSetup := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancelSetup()
	conn, err := pgx.Connect(setupCtx, dsn)
	require.NoError(t, err, "connect to the integration database")
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		assert.NoError(t, conn.Close(ctx))
	})

	schema := "integration_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{schema}.Sanitize()
	_, err = conn.Exec(setupCtx, "CREATE SCHEMA "+quoted)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, dropErr := conn.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE")
		assert.NoError(t, dropErr, "remove the integration schema")
	})
	_, err = conn.Exec(setupCtx, "SET search_path TO "+quoted)
	require.NoError(t, err)
	entries, err := migrations.Up.ReadDir(".")
	require.NoError(t, err)
	for _, entry := range entries {
		sql, readErr := migrations.Up.ReadFile(entry.Name())
		require.NoError(t, readErr)
		_, err = conn.Exec(setupCtx, string(sql))
		require.NoError(t, err, "apply %s", entry.Name())
	}

	query := u.Query()
	query.Set("search_path", schema)
	query.Set("statement_timeout", "5000")
	u.RawQuery = query.Encode()
	database, err := db.Open(setupCtx, u.String())
	require.NoError(t, err)
	// Cleanups run in reverse order: close the pool before dropping the schema.
	t.Cleanup(database.Close)
	return database
}
