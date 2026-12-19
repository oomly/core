//go:build integration

package auth_test

import (
	"encoding/json"
	"net/http"
	"oomly/internal/models"
	"oomly/tests/internal/testenv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRegisterAccountRejectsDuplicateEmail(t *testing.T) {
	t.Parallel()
	database := testenv.NewDatabase(t)
	ctx := t.Context()
	const email = "alice@example.com"
	const hash = "stored-password-hash"

	alice, err := database.RegisterAccount(ctx, "alice", "Alice", email, hash)
	require.NoError(t, err)
	_, err = database.RegisterAccount(ctx, "bob", "Bob", email, "other-hash")
	require.ErrorIs(t, err, models.ErrEmailTaken)

	// The failed registration must leave the username available for a retry.
	bob, err := database.RegisterAccount(ctx, "bob", "Bob", "bob@example.com", "other-hash")
	require.NoError(t, err)
	require.NotEqual(t, alice.ID, bob.ID)
	account, err := database.GetPasswordAccount(ctx, email)
	require.NoError(t, err)
	expected := alice
	expected.PasswordHash = hash
	require.Equal(t, expected, account)

	server := testenv.NewServer(t, database)
	res := testenv.Request(t, server, http.MethodGet, "/api/v1/users/"+alice.ID.String(), "", "")
	profile := testenv.Resource[map[string]json.RawMessage](t, res, http.StatusOK)
	require.Len(t, profile, 5)
	require.NotContains(t, string(res.Body), hash)
}

func TestUserWithoutCredentialsCannotCreateSession(t *testing.T) {
	t.Parallel()
	database := testenv.NewDatabase(t)
	ctx := t.Context()
	user, err := database.CreateUser(ctx, "alice", "Alice")
	require.NoError(t, err)
	_, err = database.GetUserPasswordHash(ctx, user.ID)
	require.ErrorIs(t, err, models.ErrUserNotFound)
	require.ErrorIs(t, database.CreateSession(ctx, user.ID, "", []byte("session-token-hash"), time.Now().Add(time.Hour)), models.ErrInvalidLogin)
}

func TestSessionAvailableImmediatelyAfterRegistration(t *testing.T) {
	t.Parallel()
	database := testenv.NewDatabase(t)
	ctx := t.Context()
	const oldHash = "old-password-hash"
	const newHash = "new-password-hash"
	user, err := database.RegisterAccount(ctx, "alice", "Alice", "alice@example.com", oldHash)
	require.NoError(t, err)

	tokenHash := []byte("session-token-hash")
	expires := time.Now().Add(time.Hour)
	require.NoError(t, database.CreateSession(ctx, user.ID, oldHash, tokenHash, expires))
	id, err := database.GetSessionUser(ctx, tokenHash)
	require.NoError(t, err)
	require.Equal(t, user.ID, id)

	require.NoError(t, database.ChangePassword(ctx, user.ID, oldHash, newHash))
	_, err = database.GetSessionUser(ctx, tokenHash)
	require.ErrorIs(t, err, models.ErrInvalidToken)
	require.ErrorIs(t, database.CreateSession(ctx, user.ID, oldHash, tokenHash, expires), models.ErrInvalidLogin)
	require.NoError(t, database.CreateSession(ctx, user.ID, newHash, tokenHash, expires))
}
