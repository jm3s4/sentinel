//go:build windows

package hosts

// hostsPath returns the path to the hosts file.
func hostsPath() string {
	return `C:\Windows\System32\drivers\etc\hosts`
}
