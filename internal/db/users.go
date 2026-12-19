package db

import (
	"context"
	"errors"
	"fmt"
	"oomly/internal/models"

	dbsql "oomly/internal/db/internal"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (d *DB) CreateUser(ctx context.Context, username, displayName string) (models.User, error) {
	row, err := d.queries.CreateUser(ctx, dbsql.CreateUserParams{Username: username, DisplayName: displayName})
	if err != nil {
		return models.User{}, userError("create user", err)
	}
	return models.User{
		ID: row.ID, Username: row.Username, DisplayName: row.DisplayName,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (d *DB) GetUser(ctx context.Context, id uuid.UUID) (models.User, error) {
	row, err := d.queries.GetUser(ctx, id)
	if err != nil {
		return models.User{}, userError("get user", err)
	}
	return models.User{
		ID: row.ID, Username: row.Username, DisplayName: row.DisplayName,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (d *DB) UpdateUser(ctx context.Context, id uuid.UUID, username, displayName string) (models.User, error) {
	row, err := d.queries.UpdateUser(ctx, dbsql.UpdateUserParams{ID: id, Username: username, DisplayName: displayName})
	if err != nil {
		return models.User{}, userError("update user", err)
	}
	return models.User{
		ID: row.ID, Username: row.Username, DisplayName: row.DisplayName,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (d *DB) DeleteUser(ctx context.Context, id uuid.UUID) error {
	count, err := d.queries.DeleteUser(ctx, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if count == 0 {
		return models.ErrUserNotFound
	}
	return nil
}

func userError(operation string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrUserNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_username_key" {
		return models.ErrUsernameTaken
	}

	return fmt.Errorf("%s: %w", operation, err)
}
