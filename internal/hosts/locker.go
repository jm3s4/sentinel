package hosts

import "context"

// Locker defines the interface for protecting the hosts file.
type Locker interface {
	// Lock makes the hosts file immutable.
	Lock(ctx context.Context) error

	// Unlock makes the hosts file writable again.
	Unlock(ctx context.Context) error

	// IsLocked checks if the hosts file is currently locked.
	IsLocked(ctx context.Context) (bool, error)
}
