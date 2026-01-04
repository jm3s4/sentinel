// Package hosts provides functionality for managing system hosts file entries.
package hosts

// Manager handles modification of the system hosts file.
type Manager struct {
	path   string
	locker Locker
}

// Entry represents a single hosts file entry.
type Entry struct {
	// IP is the local IP address (typically "127.0.0.1" or "0.0.0.0")
	IP string

	// Domain is the domain name to block
	Domain string

	// Comment is an optional comment for this entry
	Comment string
}
