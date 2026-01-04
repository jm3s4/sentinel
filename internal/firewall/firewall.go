package firewall

import "context"

// Firewall defines the interface for managing platform-specific firewall rules.
// Implementations exist for iptables (Linux), pf (macOS), and Windows Firewall.
type Firewall interface {
	// Add creates firewall rules to block traffic to the given domains.
	Add(ctx context.Context, domains []string) error

	// Remove deletes firewall rules for the given domains.
	Remove(ctx context.Context, domains []string) error

	// List returns all domains with active firewall rules managed by Sentinel.
	List(ctx context.Context) ([]string, error)

	// IsSupported returns true if firewall management is available on this platform.
	IsSupported() bool

	// Clear removes all Sentinel-managed firewall rules.
	Clear(ctx context.Context) error
}

// Rule represents a single firewall rule.
type Rule struct {
	// ID is a unique identifier for this rule.
	ID string

	// Domain is the target domain.
	Domain string

	// Protocol is the network protocol ("tcp", "udp", or "all").
	Protocol string

	// Direction is the traffic direction ("inbound", "outbound", or "both").
	Direction string

	// Action is what to do with matching traffic ("block" or "allow").
	Action string
}
