package db

import (
	"context"
	"errors"
	"fmt"
	"oomly/internal/models"
	"time"

	dbsql "oomly/internal/db/internal"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

func (d *DB) RegisterAccount(ctx context.Context, username, displayName, email, passwordHash string) (models.User, error) {
	row, err := d.queries.RegisterAccount(ctx, dbsql.RegisterAccountParams{
		Username: username, DisplayName: displayName,
		Email: pgtype.Text{String: email, Valid: true}, PasswordHash: pgtype.Text{String: passwordHash, Valid: true},
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
			return models.User{}, models.ErrEmailTaken
		}
		return models.User{}, userError("register account", err)
	}
	return models.User{
		ID: row.ID, Username: row.Username, DisplayName: row.DisplayName,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (d *DB) GetPasswordAccount(ctx context.Context, email string) (models.User, error) {
	row, err := d.queries.GetPasswordAccount(ctx, pgtype.Text{String: email, Valid: true})
	if err != nil {
		return models.User{}, userError("find password account", err)
	}
	return models.User{
		ID: row.ID, Username: row.Username, DisplayName: row.DisplayName,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, PasswordHash: row.PasswordHash.String,
	}, nil
}

func (d *DB) GetUserPasswordHash(ctx context.Context, userID uuid.UUID) (string, error) {
	hash, err := d.queries.GetUserPasswordHash(ctx, userID)
	if err != nil {
		return "", userError("find password credential", err)
	}
	return hash.String, nil
}

func (d *DB) CreateSession(ctx context.Context, userID uuid.UUID, passwordHash string, hash []byte, expires time.Time) error {
	return d.withAuthTx(ctx, func(q *dbsql.Queries) error {
		// Serialize session creation with password changes and account deletion.
		if _, err := q.LockUser(ctx, userID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return models.ErrInvalidLogin
			}
			return fmt.Errorf("lock account for login: %w", err)
		}
		count, err := q.CreateSession(ctx, dbsql.CreateSessionParams{
			UserID: userID, PasswordHash: pgtype.Text{String: passwordHash, Valid: true},
			TokenHash: hash, ExpiresAt: expires,
		})
		if err != nil {
			return fmt.Errorf("create session: %w", err)
		}
		if count == 0 {
			return models.ErrInvalidLogin
		}
		return nil
	})
}

func (d *DB) GetSessionUser(ctx context.Context, hash []byte) (uuid.UUID, error) {
	id, err := d.queries.GetSessionUser(ctx, hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, models.ErrInvalidToken
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("get session: %w", err)
	}
	return id, nil
}

func (d *DB) DeleteSession(ctx context.Context, hash []byte) error {
	if err := d.queries.DeleteSession(ctx, hash); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (d *DB) ChangePassword(ctx context.Context, userID uuid.UUID, oldHash, newHash string) error {
	return d.withAuthTx(ctx, func(q *dbsql.Queries) error {
		if _, err := q.LockUser(ctx, userID); err != nil {
			return userError("lock account for password change", err)
		}
		count, err := q.UpdatePasswordCredential(ctx, dbsql.UpdatePasswordCredentialParams{
			UserID:  userID,
			OldHash: pgtype.Text{String: oldHash, Valid: true}, NewHash: pgtype.Text{String: newHash, Valid: true},
		})
		if err != nil {
			return fmt.Errorf("update password credential: %w", err)
		}
		if count == 0 {
			return models.ErrInvalidLogin
		}
		if err := q.DeleteUserSessions(ctx, userID); err != nil {
			return fmt.Errorf("revoke user sessions: %w", err)
		}
		return nil
	})
}

func (d *DB) DeleteExpiredSessions(ctx context.Context) error {
	if err := d.queries.DeleteExpiredSessions(ctx); err != nil {
		return fmt.Errorf("delete expired sessions: %w", err)
	}
	return nil
}

func (d *DB) withAuthTx(ctx context.Context, fn func(*dbsql.Queries) error) error {
	err := pgx.BeginFunc(ctx, d.pool, func(tx pgx.Tx) error { return fn(d.queries.WithTx(tx)) })
	if err != nil {
		return fmt.Errorf("account transaction: %w", err)
	}
	return nil
}
