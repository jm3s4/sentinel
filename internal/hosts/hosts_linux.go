//go:build linux

package hosts

// hostsPath returns the path to the hosts file.
func hostsPath() string {
	return "/etc/hosts"
}
