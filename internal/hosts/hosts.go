package hosts

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/ju4n97/sentinel/internal/envvar"
)

const ipv4 = "127.0.0.1"
const ipv6 = "::1"

const markerPrefix = "# SENTINEL_"
const markerStart = markerPrefix + "START"
const markerEnd = markerPrefix + "END"
const markerEntry = markerPrefix + "ENTRY"
const markerDoNotRemove = " - Do not remove this line"

// Hosts manages hosts file operations.
type Hosts struct {
	path string
}

// New creates a new hosts manager.
func New() *Hosts {
	if v := os.Getenv(envvar.SentinelHostsFile); v != "" {
		return &Hosts{
			path: v,
		}
	}

	return &Hosts{
		path: hostsPath(),
	}
}

// Add adds domains to the hosts file.
func (h *Hosts) Add(ctx context.Context, domains []string) error {
	data, err := os.ReadFile(h.path)
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")

	hasMarker := false
	for _, line := range lines {
		if strings.HasPrefix(line, markerStart) {
			hasMarker = true
			break
		}
	}

	if !hasMarker {
		lines = append(lines, markerStart+markerDoNotRemove)
	}

	for _, domain := range domains {
		entry := fmt.Sprintf("%s %s %s", ipv4, domain, markerEntry)
		lines = append(lines, entry)
	}

	lines = append(lines, markerEnd+markerDoNotRemove)

	content := strings.Join(lines, "\n")

	return os.WriteFile(h.path, []byte(content), 0644)
}

// Remove removes domains from the hosts file.
func (h *Hosts) Remove(ctx context.Context, domains []string) error {
	data, err := os.ReadFile(h.path)
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	filtered := make([]string, 0, len(lines))

	lookup := map[string]bool{}
	for _, domain := range domains {
		lookup[domain] = true
	}

	for _, line := range lines {
		shouldKeep := true

		// remove entries with SENTINEL marker for specified domains
		if strings.Contains(line, markerPrefix) {
			for domain := range lookup {
				if strings.Contains(line, domain) {
					shouldKeep = false
					break
				}
			}
		}

		if shouldKeep {
			filtered = append(filtered, line)
		}
	}

	content := strings.Join(filtered, "\n")

	return os.WriteFile(h.path, []byte(content), 0644)
}
