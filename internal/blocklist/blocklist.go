package blocklist

import "time"

// Blocklist represents a collection of domains to block.
type Blocklist struct {
	ID            string
	Name          string
	Description   string
	DomainCount   int
	Category      string
	URL           string
	LastUpdatedAt time.Time
}
