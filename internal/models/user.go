// Package models defines application data models and their errors.
package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	// ErrUserNotFound indicates that the user ID does not exist.
	ErrUserNotFound = errors.New("user not found")
	// ErrUsernameTaken indicates that a user already has the requested username.
	ErrUsernameTaken = errors.New("username already taken")
)

// User is a stored user profile.
type User struct {
	ID           uuid.UUID
	Username     string
	DisplayName  string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	PasswordHash string
}
