package firewall

import (
	"context"
	"errors"
	"fmt"
	"net"
)

// resolveIPs resolves domains to IP addresses.
func resolveIPs(ctx context.Context, domains []string) ([]string, error) {
	ips := make([]string, 0, len(domains))

	for _, domain := range domains {
		addr, err := net.DefaultResolver.LookupIP(ctx, "ip", domain)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve %s: %w", domain, err)
		}

		for _, ip := range addr {
			ips = append(ips, ip.String())
		}
	}

	if len(ips) == 0 {
		return nil, errors.New("no IP addresses resolved")
	}

	return ips, nil
}
