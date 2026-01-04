package version

import (
	"testing"

	"github.com/gkampitakis/go-snaps/snaps"
	"github.com/stretchr/testify/require"
)

func TestStringSnapshot(t *testing.T) {
	version = "v1.2.3"
	branch = "main"
	shortCommit = "abc123"
	fullCommit = "abc123def456"
	date = "2025-01-01T00:00:00Z"
	os = "linux"
	arch = "amd64"

	snaps.MatchSnapshot(t, String())
}

func TestGetters(t *testing.T) {
	version = "v1.0.0"
	branch = "dev"
	shortCommit = "s1"
	fullCommit = "f1"
	date = "2025-01-02T00:00:00Z"
	os = "darwin"
	arch = "arm64"

	require.Equal(t, "v1.0.0", GetVersion())
	require.Equal(t, "dev", GetBranch())
	require.Equal(t, "s1", GetShortCommit())
	require.Equal(t, "f1", GetFullCommit())
	require.Equal(t, "2025-01-02T00:00:00Z", GetDate())
	require.Equal(t, "darwin", GetOS())
	require.Equal(t, "arm64", GetArch())
}

func TestIsProd(t *testing.T) {
	tests := []struct {
		ver  string
		want bool
	}{
		{"dev", false},
		{"test", false},
		{"local", false},
		{"", false},
		{"v1.2.3", true},
	}

	for _, tt := range tests {
		t.Run(tt.ver, func(t *testing.T) {
			version = tt.ver
			require.Equal(t, tt.want, IsProd())
		})
	}
}
