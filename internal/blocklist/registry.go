package blocklist

import "context"

// Registry defines the interface for managing the blocklist registry.
type Registry interface {
	// List returns all available blocklists in the registry
	List(ctx context.Context) ([]*Blocklist, error)

	// Get retrieves a specific blocklist by ID
	Get(ctx context.Context, id string) (*Blocklist, error)

	// Add registers a new blocklist with the given ID and URL
	Add(ctx context.Context, id, url string) error

	// Remove removes a blocklist by ID
	Remove(ctx context.Context, id string) error
}
