//go:build linux

package firewall

import (
	"context"
	"fmt"
	"os/exec"
)

// iptablesImpl implements the firewall using iptables.
type iptablesImpl struct{}

// newPlatformFirewall returns a new iptables implementation.
func newPlatformFirewall() Firewall {
	return &iptablesImpl{}
}

// IsSupported implements [Firewall].
func (i *iptablesImpl) IsSupported() bool {
	return true
}

// Block implements [Firewall].
func (i *iptablesImpl) Block(ctx context.Context, domains []string) error {
	ips, err := resolveIPs(ctx, domains)
	if err != nil {
		return fmt.Errorf("failed to resolve domains: %w", err)
	}

	for _, ip := range ips {
		cmd := exec.CommandContext(
			ctx,
			"iptables",
			"-C", "OUTPUT", "-d", ip, "-j", "DROP",
		)
		if err := cmd.Run(); err == nil {
			continue // rule already exists
		}

		if err := exec.CommandContext(
			ctx,
			"iptables",
			"-A", "OUTPUT", "-d", ip, "-j", "DROP",
		).Run(); err != nil {
			return fmt.Errorf("failed to add iptables rule: %w", err)
		}
	}

	return nil
}

// Unblock implements [Firewall].
func (i *iptablesImpl) Unblock(ctx context.Context, domains []string) error {
	ips, err := resolveIPs(ctx, domains)
	if err != nil {
		return fmt.Errorf("failed to resolve domains: %w", err)
	}

	for _, ip := range ips {
		if err = exec.CommandContext(
			ctx,
			"iptables",
			"-D", "OUTPUT", "-d", ip, "-j", "DROP",
		).Run(); err != nil {
			return fmt.Errorf("failed to remove iptables rule: %w", err)
		}
	}

	return nil
}
