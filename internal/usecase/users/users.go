// Package users implements user profile operations.
package users

import (
	"context"
	"errors"
	"oomly/internal/models"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	// ErrNamesRequired indicates that at least one profile name is empty.
	ErrNamesRequired = errors.New("username and display_name are required")
	// ErrNamesTooLong indicates that at least one profile name exceeds its limit.
	ErrNamesTooLong = errors.New("username or display_name is too long")
)

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -source=users.go -destination=mocks/repository.go -package=mocks

// Repository provides the persistence operations for user profiles.
type Repository interface {
	CreateUser(ctx context.Context, username, displayName string) (models.User, error)
	GetUser(ctx context.Context, id uuid.UUID) (models.User, error)
	UpdateUser(ctx context.Context, id uuid.UUID, username, displayName string) (models.User, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
}

// UseCase manages user profiles.
type UseCase struct {
	repo Repository
}

func New(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) Create(ctx context.Context, username, displayName string) (models.User, error) {
	username, displayName, err := validateUserNames(username, displayName)
	if err != nil {
		return models.User{}, err
	}
	return u.repo.CreateUser(ctx, username, displayName)
}

func (u *UseCase) Get(ctx context.Context, id uuid.UUID) (models.User, error) {
	return u.repo.GetUser(ctx, id)
}

func (u *UseCase) Update(ctx context.Context, id uuid.UUID, username, displayName string) (models.User, error) {
	username, displayName, err := validateUserNames(username, displayName)
	if err != nil {
		return models.User{}, err
	}
	return u.repo.UpdateUser(ctx, id, username, displayName)
}

func (u *UseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return u.repo.DeleteUser(ctx, id)
}

func validateUserNames(username, displayName string) (string, string, error) {
	username = strings.TrimSpace(username)
	displayName = strings.TrimSpace(displayName)
	if username == "" || displayName == "" {
		return "", "", ErrNamesRequired
	}
	if utf8.RuneCountInString(username) > 64 || utf8.RuneCountInString(displayName) > 100 {
		return "", "", ErrNamesTooLong
	}
	return username, displayName, nil
}
