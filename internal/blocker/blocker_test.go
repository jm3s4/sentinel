package blocker

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ju4n97/sentinel/internal/config"
	"github.com/ju4n97/sentinel/internal/envvar"
	"github.com/ju4n97/sentinel/internal/feed"
	"github.com/ju4n97/sentinel/internal/hosts"
	"github.com/stretchr/testify/require"
)

type mockSink struct {
	messages []*feed.Message
}

func (m *mockSink) Send(msg *feed.Message) (string, bool, error) {
	m.messages = append(m.messages, msg)
	return "", false, nil
}

func (m *mockSink) Close() error {
	return nil
}

func (m *mockSink) getMessagesByType(t feed.Type) []*feed.Message {
	var msgs []*feed.Message
	for _, msg := range m.messages {
		if msg.Type == t {
			msgs = append(msgs, msg)
		}
	}
	return msgs
}

type mockFirewall struct {
	blocked   []string
	unblocked []string
	supported bool
}

func (m *mockFirewall) IsSupported() bool {
	return m.supported
}

func (m *mockFirewall) Block(ctx context.Context, domains []string) error {
	m.blocked = append(m.blocked, domains...)
	return nil
}

func (m *mockFirewall) Unblock(ctx context.Context, domains []string) error {
	m.unblocked = append(m.unblocked, domains...)
	return nil
}

func setupTest(t *testing.T) (*Blocker, string, *mockFirewall, *mockSink) {
	tmpDir := t.TempDir()

	hostsFile := filepath.Join(tmpDir, "hosts")
	hostsContent := `# Static table lookup for hostnames.
# See hosts(5) for details.
127.0.0.1        localhost
::1              localhost
`
	err := os.WriteFile(hostsFile, []byte(hostsContent), 0644)
	require.NoError(t, err)

	// override the hosts file location
	t.Setenv(envvar.SentinelHostsFile, hostsFile)

	cfg := &config.Config{
		Firewall: config.FirewallConfig{
			Enabled: false,
		},
	}

	hostsMgr := hosts.New()
	fw := &mockFirewall{supported: true}
	sink := &mockSink{}

	blocker := New(cfg, hostsMgr, fw, sink)

	return blocker, hostsFile, fw, sink
}

func TestBlocker_New(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{}
	hostsMgr := hosts.New()
	fw := &mockFirewall{}
	sink := &mockSink{}

	blocker := New(cfg, hostsMgr, fw, sink)

	require.NotNil(t, blocker)
	require.Equal(t, cfg, blocker.cfg)
	require.Equal(t, hostsMgr, blocker.hosts)
	require.Equal(t, sink, blocker.sink)
}

func TestBlocker_Block(t *testing.T) {
	t.Run("block websites only", func(t *testing.T) {
		b, _, fw, sink := setupTest(t)

		opts := &BlockOptions{
			Websites: []string{"example.com", "test.com"},
			Duration: time.Hour,
		}

		err := b.Block(t.Context(), opts)
		require.NoError(t, err)

		// verify sink messages
		sections := sink.getMessagesByType(feed.Section)
		require.GreaterOrEqual(t, len(sections), 1)
		require.Equal(t, "Blocking websites", sections[0].Title)

		successMsgs := sink.getMessagesByType(feed.Success)
		require.GreaterOrEqual(t, len(successMsgs), 1)

		// verify firewall not called (disabled in config)
		require.Equal(t, 0, len(fw.blocked))
	})

	t.Run("block with firewall enabled", func(t *testing.T) {
		b, _, fw, _ := setupTest(t)

		opts := &BlockOptions{
			Websites: []string{"facebook.com"},
			Firewall: true,
			Duration: 30 * time.Minute,
		}

		err := b.Block(t.Context(), opts)
		require.NoError(t, err)

		// verify firewall was called
		require.Greater(t, len(fw.blocked), 0)
	})

	t.Run("block with until time", func(t *testing.T) {
		b, _, _, _ := setupTest(t)

		until := time.Now().Add(2 * time.Hour)
		opts := &BlockOptions{
			Websites: []string{"site.com"},
			Until:    until,
		}

		err := b.Block(t.Context(), opts)
		require.NoError(t, err)
	})

	t.Run("block with challenges", func(t *testing.T) {
		b, _, _, _ := setupTest(t)

		opts := &BlockOptions{
			Websites:   []string{"social.com"},
			Challenges: []string{"cooldown", "password"},
			Duration:   time.Hour,
		}

		err := b.Block(t.Context(), opts)
		require.NoError(t, err)
	})

	t.Run("block indefinitely", func(t *testing.T) {
		b, _, _, _ := setupTest(t)

		opts := &BlockOptions{
			Websites: []string{"thiswillbeblockedforever.com"},
			// no duration or until
		}

		err := b.Block(t.Context(), opts)
		require.NoError(t, err)
	})

	t.Run("block empty websites", func(t *testing.T) {
		b, _, _, _ := setupTest(t)

		opts := &BlockOptions{
			Websites: []string{},
			Duration: time.Hour,
		}

		err := b.Block(t.Context(), opts)
		require.NoError(t, err)
	})
}

func TestBlocker_Unblock(t *testing.T) {
	t.Run("unblock without challenges", func(t *testing.T) {
		b, hostsFile, fw, sink := setupTest(t)

		// add domain to hosts file
		content := "127.0.0.1 localhost\n127.0.0.1 example.com # SENTINEL_ENTRY\n"
		err := os.WriteFile(hostsFile, []byte(content), 0644)
		require.NoError(t, err)

		opts := UnblockOptions{
			Websites: []string{"example.com"},
		}

		err = b.Unblock(t.Context(), opts)
		require.NoError(t, err)

		// verify messages sent
		sections := sink.getMessagesByType(feed.Section)
		require.GreaterOrEqual(t, len(sections), 1)

		// verify firewall called
		require.Greater(t, len(fw.unblocked), 0)
	})

	t.Run("unblock when not blocked should not error", func(t *testing.T) {
		b, _, _, _ := setupTest(t)

		opts := UnblockOptions{
			Websites: []string{"example.com"},
		}

		err := b.Unblock(t.Context(), opts)
		require.NoError(t, err)
	})
}

func TestBlocker_ResolveDomains(t *testing.T) {
	t.Run("resolve websites only", func(t *testing.T) {
		b, _, _, _ := setupTest(t)

		websites := []string{"site1.com", "site2.com"}
		domains, err := b.resolveDomains(t.Context(), websites, nil)
		require.NoError(t, err)
		require.Equal(t, websites, domains)
	})

	t.Run("resolve with empty lists", func(t *testing.T) {
		b, _, _, _ := setupTest(t)

		domains, err := b.resolveDomains(t.Context(), []string{}, []string{})
		require.NoError(t, err)
		require.Equal(t, 0, len(domains))
	})
}
