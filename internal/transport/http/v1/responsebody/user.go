// Package responsebody defines JSON response bodies for the v1 API.
package responsebody

import (
	"oomly/internal/models"
	"time"

	"github.com/google/uuid"
)

// User is the public representation of a user.
type User struct {
	ID          uuid.UUID `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NewUser copies the public fields of a user into a response body.
func NewUser(user models.User) User {
	return User{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}
}
