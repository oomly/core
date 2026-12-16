package users_test

import (
	"context"
	"oomly/internal/models"
	"oomly/internal/usecase/users"
	"oomly/internal/usecase/users/mocks"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestUserNameRules(t *testing.T) {
	id := uuid.New()
	for _, op := range []struct {
		name   string
		run    func(*users.UseCase, context.Context, string, string) (models.User, error)
		expect func(*mocks.MockRepository, context.Context, string, string) models.User
	}{
		{
			name: "create",
			run:  (*users.UseCase).Create,
			expect: func(repo *mocks.MockRepository, ctx context.Context, username, displayName string) models.User {
				saved := models.User{ID: id, Username: username, DisplayName: displayName}
				repo.EXPECT().CreateUser(ctx, username, displayName).Return(saved, nil)
				return saved
			},
		},
		{
			name: "update",
			run: func(u *users.UseCase, ctx context.Context, username, displayName string) (models.User, error) {
				return u.Update(ctx, id, username, displayName)
			},
			expect: func(repo *mocks.MockRepository, ctx context.Context, username, displayName string) models.User {
				saved := models.User{ID: id, Username: username, DisplayName: displayName}
				repo.EXPECT().UpdateUser(ctx, id, username, displayName).Return(saved, nil)
				return saved
			},
		},
	} {
		t.Run(op.name, func(t *testing.T) {
			for _, tc := range []struct {
				name, username, displayName string
				wantErr                     error
			}{
				{name: "trimmed names", username: " alice ", displayName: " Alice "},
				{name: "Unicode at both limits", username: strings.Repeat("я", 64), displayName: strings.Repeat("界", 100)},
				{name: "empty username", username: "  ", displayName: "Alice", wantErr: users.ErrNamesRequired},
				{name: "empty display name", username: "alice", displayName: "  ", wantErr: users.ErrNamesRequired},
				{name: "username too long", username: strings.Repeat("я", 65), displayName: "Alice", wantErr: users.ErrNamesTooLong},
				{name: "display name too long", username: "alice", displayName: strings.Repeat("界", 101), wantErr: users.ErrNamesTooLong},
			} {
				t.Run(tc.name, func(t *testing.T) {
					repo := mocks.NewMockRepository(gomock.NewController(t))
					ctx := t.Context()
					var want models.User
					if tc.wantErr == nil {
						want = op.expect(repo, ctx, strings.TrimSpace(tc.username), strings.TrimSpace(tc.displayName))
					}

					got, err := op.run(users.New(repo), ctx, tc.username, tc.displayName)
					require.ErrorIs(t, err, tc.wantErr)
					require.Equal(t, want, got)
				})
			}
		})
	}
}
