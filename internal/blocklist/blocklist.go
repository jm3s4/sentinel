package blocklist

import (
	"context"

	"github.com/ju4n97/sentinel/internal/config"
)

// Blocklist manages blocklist operations.
type Blocklist struct {
	cfg *config.Config
}

// New creates a new blocklist manager.
func New(cfg *config.Config) *Blocklist {
	return &Blocklist{
		cfg: cfg,
	}
}

// GetDomains retrieves all domains from a blocklist.
func (b *Blocklist) GetDomains(ctx context.Context, id string) ([]string, error) {
	// TODO: Implement blocklist fetching, caching, parsing
	return nil, nil
}
