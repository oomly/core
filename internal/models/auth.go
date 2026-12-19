package models

import "errors"

var (
	// ErrEmailTaken indicates that another account has the email address.
	ErrEmailTaken = errors.New("email already registered")
	// ErrInvalidLogin indicates that credentials are missing or no longer match.
	ErrInvalidLogin = errors.New("invalid email or password")
	// ErrInvalidToken indicates that a session token is invalid or expired.
	ErrInvalidToken = errors.New("invalid or expired token")
)
