package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	dbsql "grow-together/internal/db/internal"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	// ErrUserNotFound indicates that the user ID does not exist.
	ErrUserNotFound = errors.New("user not found")
	// ErrUsernameTaken indicates that a user already has the requested username.
	ErrUsernameTaken = errors.New("username already taken")
)

// User is the stored representation of an account.
type User struct {
	ID          uuid.UUID `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (d *DB) CreateUser(ctx context.Context, username, displayName string) (User, error) {
	row, err := d.queries.CreateUser(ctx, dbsql.CreateUserParams{Username: username, DisplayName: displayName})
	if err != nil {
		return User{}, userError("create user", err)
	}
	return toUser(row), nil
}

func (d *DB) GetUser(ctx context.Context, id uuid.UUID) (User, error) {
	row, err := d.queries.GetUser(ctx, id)
	if err != nil {
		return User{}, userError("get user", err)
	}
	return toUser(row), nil
}

func (d *DB) UpdateUser(ctx context.Context, id uuid.UUID, username, displayName string) (User, error) {
	row, err := d.queries.UpdateUser(ctx, dbsql.UpdateUserParams{ID: id, Username: username, DisplayName: displayName})
	if err != nil {
		return User{}, userError("update user", err)
	}
	return toUser(row), nil
}

func (d *DB) DeleteUser(ctx context.Context, id uuid.UUID) error {
	count, err := d.queries.DeleteUser(ctx, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if count == 0 {
		return ErrUserNotFound
	}
	return nil
}

func toUser(row dbsql.User) User {
	return User{
		ID: row.ID, Username: row.Username, DisplayName: row.DisplayName,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func userError(operation string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUserNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_username_key" {
		return ErrUsernameTaken
	}

	return fmt.Errorf("%s: %w", operation, err)
}
