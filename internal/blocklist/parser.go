package blocklist

import "context"

// Parser defines the interface for parsing blocklist formats.
type Parser interface {
	// Parse extracts domains from blocklist content
	// Supports various formats: plain text, hosts file, etc.
	Parse(ctx context.Context, content []byte) ([]string, error)
}
