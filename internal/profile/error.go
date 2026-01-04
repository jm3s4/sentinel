package profile

import "errors"

var (
	// ErrNotFound is returned when a profile is not found.
	ErrNotFound = errors.New("profile not found")

	// ErrAlreadyExists is returned when a profile already exists.
	ErrAlreadyExists = errors.New("profile already exists")
)
