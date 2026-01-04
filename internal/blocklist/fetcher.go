package blocklist

import "context"

// Fetcher defines the interface for downloading blocklists.
type Fetcher interface {
	// Fetch downloads a blocklist from the given URL
	Fetch(ctx context.Context, url string) ([]byte, error)

	// FetchIfModified downloads only if the remote content has changed
	// Returns nil if not modified
	FetchIfModified(ctx context.Context, url, etag string) ([]byte, string, error)
}
