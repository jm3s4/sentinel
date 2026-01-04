//go:build windows

package firewall

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// windowsImpl implements the firewall using Windows Firewall.
type windowsImpl struct{}

// newPlatformFirewall returns a new Windows Firewall implementation.
func newPlatformFirewall() Firewall {
	return &windowsImpl{}
}

// IsSupported implements [Firewall].
func (w *windowsImpl) IsSupported() bool {
	return true
}

// Block implements [Firewall].
func (w *windowsImpl) Block(ctx context.Context, domains []string) error {
	ips, err := resolveIPs(ctx, domains)
	if err != nil {
		return fmt.Errorf("failed to resolve domains: %w", err)
	}

	for _, ip := range ips {
		name := ruleName(ip)

		_ = removeRule(ctx, name)

		if err := addRule(ctx, name, ip); err != nil {
			return fmt.Errorf("failed to add firewall rule: %w", err)
		}
	}

	return nil
}

// Unblock implements [Firewall].
func (w *windowsImpl) Unblock(ctx context.Context, domains []string) error {
	ips, err := resolveIPs(ctx, domains)
	if err != nil {
		return fmt.Errorf("failed to resolve domains: %w", err)
	}

	for _, ip := range ips {
		if err := removeRule(ctx, ruleName(ip)); err != nil {
			return fmt.Errorf("failed to remove firewall rule: %w", err)
		}
	}

	return nil
}

func addRule(ctx context.Context, name, ip string) error {
	script := fmt.Sprintf(`
New-NetFirewallRule 
  	-DisplayName "%s" 
  	-Group "Sentinel" 
  	-Direction Outbound 
  	-Action Block 
  	-RemoteAddress %s 
  	-Profile Any 
  	-Enabled True
`, name, ip)

	return runPowerShell(ctx, script)
}

func removeRule(ctx context.Context, name string) error {
	script := fmt.Sprintf(`
Get-NetFirewallRule 
	-DisplayName "%s" 
	-ErrorAction SilentlyContinue | Remove-NetFirewallRule
`, name)

	return runPowerShell(ctx, script)
}

func runPowerShell(ctx context.Context, script string) error {
	cmd := exec.CommandContext(
		ctx,
		"powershell",
		"-NoProfile",
		"-NonInteractive",
		"-Command",
		strings.TrimSpace(script),
	)

	return cmd.Run()
}

func ruleName(ip string) string {
	return fmt.Sprintf("Sentinel::%s", ip)
}
