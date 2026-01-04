//go:build darwin

package firewall

import (
	"context"
	"fmt"
	"os"
	"os/exec"
)

const pfAnchor = "sentinel"

// pfImpl implements the firewall using pf.
type pfImpl struct{}

// newPlatformFirewall returns a new pf implementation.
func newPlatformFirewall() Firewall {
	return &pfImpl{}
}

// IsSupported implements [Firewall].
func (p *pfImpl) IsSupported() bool {
	return true
}

// Block implements [Firewall].
func (p *pfImpl) Block(ctx context.Context, domains []string) error {
	ips, err := resolveIPs(ctx, domains)
	if err != nil {
		return fmt.Errorf("failed to resolve domains: %w", err)
	}

	tmpFile, err := os.CreateTemp("", "sentinel-pf")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())

	for _, ip := range ips {
		fmt.Fprintf(tmpFile, "block drop out quick to %s\n", ip)
	}
	tmpFile.Close()

	cmd := exec.CommandContext(
		ctx,
		"pfctl",
		"-a", pfAnchor,
		"-f", tmpFile.Name(),
	)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to add pf rules: %w", err)
	}

	return nil
}

// Unblock implements [Firewall].
func (p *pfImpl) Unblock(ctx context.Context, domains []string) error {
	cmd := exec.CommandContext(
		ctx,
		"pfctl",
		"-a", pfAnchor,
		"-F", "rules",
	)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to remove pf rules: %w", err)
	}

	return nil
}
