//go:build integration

// Package migrations provides the SQL used to set up integration tests.
package migrations

import "embed"

// Up contains the migrations that build the database schema.
//
//go:embed *.up.sql
var Up embed.FS
