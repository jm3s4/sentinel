package blocklist

import (
	"context"
	"time"
)

// Cache defines the interface for caching blocklist data locally.
type Cache interface {
	// Get retrieves cached domains for a blocklist
	Get(ctx context.Context, blocklistID string) ([]string, error)

	// Set stores domains for a blocklist in the cache
	Set(ctx context.Context, blocklistID string, domains []string) error

	// Delete removes cached data for a blocklist
	Delete(ctx context.Context, blocklistID string) error

	// GetMetadata retrieves metadata about a cached blocklist
	GetMetadata(ctx context.Context, blocklistID string) (*CacheMetadata, error)
}

// CacheMetadata contains information about a cached blocklist.
type CacheMetadata struct {
	// BlocklistID is the identifier of the cached blocklist
	BlocklistID string

	// CachedAt is when the blocklist was last cached
	CachedAt time.Time

	// DomainCount is the number of domains cached
	DomainCount int

	// ETag is the HTTP ETag for conditional requests
	ETag string
}
