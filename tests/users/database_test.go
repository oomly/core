//go:build integration

package users_test

import (
	"context"
	"errors"
	"oomly/internal/models"
	"oomly/tests/internal/testenv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestConcurrentUsernameCreation(t *testing.T) {
	t.Parallel()
	database := testenv.NewDatabase(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	const writers = 8
	type result struct {
		user models.User
		err  error
	}
	results := make(chan result, writers)
	start := make(chan struct{})
	for range writers {
		go func() {
			<-start
			user, err := database.CreateUser(ctx, "same-name", "Concurrent user")
			results <- result{user, err}
		}()
	}
	close(start)
	var winner models.User
	successes, conflicts := 0, 0
	for range writers {
		res := <-results
		switch {
		case res.err == nil:
			successes++
			winner = res.user
		case errors.Is(res.err, models.ErrUsernameTaken):
			conflicts++
		default:
			t.Errorf("unexpected create error: %v", res.err)
		}
	}
	require.Equal(t, 1, successes)
	require.Equal(t, writers-1, conflicts)
	stored, err := database.GetUser(ctx, winner.ID)
	require.NoError(t, err)
	require.Equal(t, winner, stored)
}
