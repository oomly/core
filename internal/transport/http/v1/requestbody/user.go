// Package requestbody defines JSON request bodies for the v1 API.
package requestbody

// User is the request body for creating or updating a user.
type User struct {
	Username    string `json:"username" validate:"required"`
	DisplayName string `json:"display_name" validate:"required"`
}
