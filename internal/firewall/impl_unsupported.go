//go:build !linux && !darwin && !windows

package firewall

// newPlatformFirewall returns a new unsupported implementation.
func newPlatformFirewall() Firewall {
	return nil
}
