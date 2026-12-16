package db_test

import (
	"strings"
	"testing"

	"grow-together/internal/db"
	"grow-together/internal/testpostgres"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

func TestUsersPostgreSQL(t *testing.T) {
	dsn := testpostgres.Migrate(t, "../../migrations")
	ctx := t.Context()
	database, err := db.Open(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(database.Close)

	username := strings.Repeat("я", 64)
	displayName := strings.Repeat("界", 100)
	user, err := database.CreateUser(ctx, username, displayName)
	require.NoError(t, err)
	require.Equal(t, username, user.Username)
	require.Equal(t, displayName, user.DisplayName)
	require.False(t, user.CreatedAt.IsZero())

	found, err := database.GetUser(ctx, user.ID)
	require.NoError(t, err)
	require.Equal(t, user, found)

	_, err = database.CreateUser(ctx, username, "Duplicate")
	require.ErrorIs(t, err, db.ErrUsernameTaken)

	for _, tc := range []struct {
		username, displayName, constraint string
	}{
		{username + "я", displayName, "users_username_length"},
		{"", displayName, "users_username_length"},
		{username, displayName + "界", "users_display_name_length"},
		{username, "", "users_display_name_length"},
	} {
		_, err := database.UpdateUser(ctx, user.ID, tc.username, tc.displayName)
		var constraintError *pgconn.PgError
		require.ErrorAs(t, err, &constraintError)
		require.Equal(t, "23514", constraintError.Code)
		require.Equal(t, tc.constraint, constraintError.ConstraintName)
	}

	updated, err := database.UpdateUser(ctx, user.ID, "new-name", "New Name")
	require.NoError(t, err)
	require.Equal(t, "New Name", updated.DisplayName)
	require.Equal(t, user.CreatedAt, updated.CreatedAt)
	require.False(t, updated.UpdatedAt.Before(user.UpdatedAt))

	require.NoError(t, database.DeleteUser(ctx, user.ID))
	_, err = database.GetUser(ctx, user.ID)
	require.ErrorIs(t, err, db.ErrUserNotFound)
	_, err = database.UpdateUser(ctx, user.ID, username, displayName)
	require.ErrorIs(t, err, db.ErrUserNotFound)
	require.ErrorIs(t, database.DeleteUser(ctx, user.ID), db.ErrUserNotFound)
}
