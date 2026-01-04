package firewall

import (
	"context"
)

// Firewall is an interface for firewall operations.
type Firewall interface {
	// IsSupported reports whether the firewall is supported on the current platform.
	IsSupported() bool

	// Block adds firewall rules to block domains.
	Block(ctx context.Context, domains []string) error

	// Unblock removes firewall rules for domains.
	Unblock(ctx context.Context, domains []string) error
}

// firewallImpl is the concrete implementation of Firewall.
type firewallImpl struct {
	impl Firewall
}

// New creates a new firewall manager.
func New() (Firewall, error) {
	impl := newPlatformFirewall()
	if impl == nil {
		return nil, ErrUnsupported
	}

	return &firewallImpl{impl: impl}, nil
}

// IsSupported reports whether the firewall is supported on this platform.
func (f *firewallImpl) IsSupported() bool {
	return f.impl != nil
}

// Block adds firewall rules to block domains.
func (f *firewallImpl) Block(ctx context.Context, domains []string) error {
	if f.impl == nil {
		return ErrUnsupported
	}
	return f.impl.Block(ctx, domains)
}

// Unblock removes firewall rules for domains.
func (f *firewallImpl) Unblock(ctx context.Context, domains []string) error {
	if f.impl == nil {
		return ErrUnsupported
	}
	return f.impl.Unblock(ctx, domains)
}
