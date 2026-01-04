package blocker

import (
	"time"

	"github.com/ju4n97/sentinel/internal/challenge"
)

// Manager manages the blocking and unblocking of websites.
// It coordinates between hosts file modification, firewall rules,
// and challenge verification.
type Manager struct {
	Websites   []string
	Blocklists []string
}

// BlockOptions contains options for blocking websites.
type BlockOptions struct {
	Websites        []string
	Blocklists      []string
	Duration        time.Duration
	Until           time.Time
	Challenges      []challenge.Challenge
	FirewallEnabled bool
}

// UnblockOptions configures how websites should be unblocked.
type UnblockOptions struct {
	Websites   []string
	Blocklists []string
}

// BlockStatus represents the current blocking state of a website or blocklist.
type BlockStatus struct {
	Target          string // Target is the website or blocklist identifier
	Type            string // Type indicates whether this is a "website" or "blocklist"
	Active          bool
	ExpiresAt       time.Time
	Challenges      []challenge.Challenge
	FirewallEnabled bool
}
