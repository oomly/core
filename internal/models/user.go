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
	ID          uuid.UUID `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
