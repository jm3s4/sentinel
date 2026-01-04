package firewall

import "errors"

var (
	// ErrUnsupported is returned when the firewall is not supported on the current platform.
	ErrUnsupported = errors.New("firewall not supported on this platform")
)
