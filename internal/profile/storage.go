package profile

import "context"

// Store defines the interface for persisting profiles.
type Store interface {
	// Create saves a new profile
	Create(ctx context.Context, profile *Profile) error

	// Get retrieves a profile by name
	Get(ctx context.Context, name string) (*Profile, error)

	// Update modifies an existing profile
	Update(ctx context.Context, profile *Profile) error

	// Delete removes a profile by name
	Delete(ctx context.Context, name string) error

	// List returns all saved profiles
	List(ctx context.Context) ([]*Profile, error)

	// Exists checks if a profile with the given name exists
	Exists(ctx context.Context, name string) (bool, error)
}
