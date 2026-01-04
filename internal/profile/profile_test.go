package profile

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ju4n97/sentinel/internal/blocker"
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

type mockFirewall struct{}

func (m *mockFirewall) IsSupported() bool {
	return false
}

func (m *mockFirewall) Block(ctx context.Context, domains []string) error {
	return nil
}

func (m *mockFirewall) Unblock(ctx context.Context, domains []string) error {
	return nil
}

func setupTest(t *testing.T) (*Profiles, string) {
	tmpDir := t.TempDir()
	t.Setenv(envvar.SentinelConfigDir, tmpDir)

	cfg := &config.Config{}
	hostsMgr := hosts.New()
	fw := &mockFirewall{}
	sink := &mockSink{}

	p := New(cfg, hostsMgr, fw, sink)
	return p, tmpDir
}

func TestProfile_Create(t *testing.T) {
	t.Run("create new profile", func(t *testing.T) {
		p, _ := setupTest(t)

		prof := &Profile{
			Name:        "focus",
			Description: "Deep work profile",
			Websites:    []string{"news.com"},
			Blocklists:  []string{"entertainment"},
			Challenges:  []string{"math"},
			Firewall:    true,
		}

		err := p.Create(t.Context(), prof)
		require.NoError(t, err)
		require.False(t, prof.CreatedAt.IsZero())
		require.False(t, prof.UpdatedAt.IsZero())

		// verify it was saved
		loaded, err := p.Get(t.Context(), "focus")
		require.NoError(t, err)
		require.Equal(t, prof.Name, loaded.Name)
		require.Equal(t, prof.Description, loaded.Description)
	})

	t.Run("create profile with minimal fields", func(t *testing.T) {
		p, _ := setupTest(t)

		prof := &Profile{
			Name:     "minimal",
			Websites: []string{"test.com"},
		}

		err := p.Create(t.Context(), prof)
		require.NoError(t, err)
	})

	t.Run("create multiple profiles", func(t *testing.T) {
		p, _ := setupTest(t)

		profiles := []*Profile{
			{Name: "work", Websites: []string{"social.com"}},
			{Name: "study", Websites: []string{"games.com"}},
			{Name: "evening", Websites: []string{"news.com"}},
		}

		for _, prof := range profiles {
			err := p.Create(t.Context(), prof)
			require.NoError(t, err)
		}

		// verify all exist
		list, err := p.List(t.Context())
		require.NoError(t, err)
		require.Equal(t, 3, len(list))
	})
}

func TestProfile_Get(t *testing.T) {
	t.Run("get existing profile", func(t *testing.T) {
		p, _ := setupTest(t)

		original := &Profile{
			Name:        "test",
			Description: "Test profile",
			Websites:    []string{"example.com"},
			Challenges:  []string{"cooldown"},
		}

		err := p.Create(t.Context(), original)
		require.NoError(t, err)

		loaded, err := p.Get(t.Context(), "test")
		require.NoError(t, err)
		require.Equal(t, original.Name, loaded.Name)
		require.Equal(t, original.Description, loaded.Description)
		require.Equal(t, original.Websites, loaded.Websites)
		require.Equal(t, original.Challenges, loaded.Challenges)
	})

	t.Run("get non-existent profile", func(t *testing.T) {
		p, _ := setupTest(t)

		loaded, err := p.Get(t.Context(), "nonexistent")
		require.Error(t, err)
		require.Nil(t, loaded)
		require.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("get from empty profiles", func(t *testing.T) {
		p, _ := setupTest(t)

		loaded, err := p.Get(t.Context(), "any")
		require.Error(t, err)
		require.Nil(t, loaded)
	})
}

func TestProfile_List(t *testing.T) {
	t.Run("list empty profiles", func(t *testing.T) {
		p, _ := setupTest(t)

		list, err := p.List(t.Context())
		require.NoError(t, err)
		require.NotNil(t, list)
		require.Equal(t, 0, len(list))
	})

	t.Run("list multiple profiles", func(t *testing.T) {
		p, _ := setupTest(t)

		profiles := []*Profile{
			{Name: "alpha", Websites: []string{"a.com"}},
			{Name: "beta", Websites: []string{"b.com"}},
			{Name: "gamma", Websites: []string{"c.com"}},
		}

		for _, prof := range profiles {
			err := p.Create(t.Context(), prof)
			require.NoError(t, err)
		}

		list, err := p.List(t.Context())
		require.NoError(t, err)
		require.Equal(t, 3, len(list))

		names := map[string]bool{}
		for _, prof := range list {
			names[prof.Name] = true
		}

		require.True(t, names["alpha"])
		require.True(t, names["beta"])
		require.True(t, names["gamma"])
	})
}

func TestProfile_Delete(t *testing.T) {
	t.Run("delete existing profile", func(t *testing.T) {
		p, _ := setupTest(t)

		prof := &Profile{
			Name:     "todelete",
			Websites: []string{"example.com"},
		}

		err := p.Create(t.Context(), prof)
		require.NoError(t, err)

		err = p.Delete(t.Context(), "todelete")
		require.NoError(t, err)

		// verify it's gone
		_, err = p.Get(t.Context(), "todelete")
		require.Error(t, err)
	})

	t.Run("delete non-existent profile", func(t *testing.T) {
		p, _ := setupTest(t)

		err := p.Delete(t.Context(), "nonexistent")
		require.Error(t, err)
		require.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("delete one of many profiles", func(t *testing.T) {
		p, _ := setupTest(t)

		profiles := []*Profile{
			{Name: "keep1", Websites: []string{"a.com"}},
			{Name: "delete", Websites: []string{"b.com"}},
			{Name: "keep2", Websites: []string{"c.com"}},
		}

		for _, prof := range profiles {
			err := p.Create(t.Context(), prof)
			require.NoError(t, err)
		}

		err := p.Delete(t.Context(), "delete")
		require.NoError(t, err)

		list, err := p.List(t.Context())
		require.NoError(t, err)
		require.Equal(t, 2, len(list))

		// verify correct ones remain
		_, err = p.Get(t.Context(), "keep1")
		require.NoError(t, err)
		_, err = p.Get(t.Context(), "keep2")
		require.NoError(t, err)
		_, err = p.Get(t.Context(), "delete")
		require.Error(t, err)
	})
}

func TestProfile_ProfilesPath(t *testing.T) {
	t.Run("with environment variable", func(t *testing.T) {
		tmpDir := t.TempDir()
		t.Setenv(envvar.SentinelConfigDir, tmpDir)

		p := &Profiles{}
		path, err := p.profilesPath()
		require.NoError(t, err)
		require.Equal(t, filepath.Join(tmpDir, "profiles.json"), path)
	})

	t.Run("without environment variable", func(t *testing.T) {
		os.Unsetenv(envvar.SentinelConfigDir)

		p := &Profiles{}
		path, err := p.profilesPath()
		require.NoError(t, err)
		require.Contains(t, path, ".sentinel")
		require.Contains(t, path, "profiles.json")
	})
}

func TestProfile_SaveLoad(t *testing.T) {
	t.Run("save and load profiles", func(t *testing.T) {
		p, tmpDir := setupTest(t)

		profiles := []*Profile{
			{
				Name:        "profile1",
				Description: "First profile",
				Websites:    []string{"site1.com"},
				Firewall:    true,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			},
			{
				Name:        "profile2",
				Description: "Second profile",
				Blocklists:  []string{"ads"},
				Firewall:    false,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			},
		}

		err := p.save(profiles)
		require.NoError(t, err)

		// verify file exists
		path := filepath.Join(tmpDir, "profiles.json")
		_, err = os.Stat(path)
		require.NoError(t, err)

		// load back
		loaded, err := p.load()
		require.NoError(t, err)
		require.Equal(t, 2, len(loaded))
		require.Equal(t, profiles[0].Name, loaded[0].Name)
		require.Equal(t, profiles[1].Name, loaded[1].Name)
	})

	t.Run("load non-existent file", func(t *testing.T) {
		p, _ := setupTest(t)

		loaded, err := p.load()
		require.NoError(t, err)
		require.NotNil(t, loaded)
		require.Equal(t, 0, len(loaded))
	})

	t.Run("load corrupted file", func(t *testing.T) {
		p, tmpDir := setupTest(t)

		// write invalid JSON
		path := filepath.Join(tmpDir, "profiles.json")
		err := os.WriteFile(path, []byte("invalid json"), 0644)
		require.NoError(t, err)

		loaded, err := p.load()
		require.Error(t, err)
		require.Nil(t, loaded)
		require.Contains(t, err.Error(), "failed to unmarshal")
	})
}

func TestProfile_RoundTrip(t *testing.T) {
	p, _ := setupTest(t)

	// create multiple profiles
	profiles := []*Profile{
		{
			Name:        "work",
			Description: "Work blocking",
			Websites:    []string{"facebook.com", "twitter.com"},
			Blocklists:  []string{"social-media", "news"},
			Challenges:  []string{"cooldown", "password"},
			Firewall:    true,
		},
		{
			Name:        "study",
			Description: "Study time",
			Websites:    []string{"youtube.com"},
			Blocklists:  []string{"entertainment"},
			Challenges:  []string{"math"},
			Firewall:    false,
		},
	}

	// create all
	for _, prof := range profiles {
		err := p.Create(t.Context(), prof)
		require.NoError(t, err)
	}

	// list and verify
	list, err := p.List(t.Context())
	require.NoError(t, err)
	require.Equal(t, 2, len(list))

	// get each individually
	for _, prof := range profiles {
		loaded, err := p.Get(t.Context(), prof.Name)
		require.NoError(t, err)
		require.Equal(t, prof.Name, loaded.Name)
		require.Equal(t, prof.Description, loaded.Description)
		require.Equal(t, prof.Websites, loaded.Websites)
		require.Equal(t, prof.Blocklists, loaded.Blocklists)
		require.Equal(t, prof.Challenges, loaded.Challenges)
		require.Equal(t, prof.Firewall, loaded.Firewall)
	}

	// delete one
	err = p.Delete(t.Context(), "work")
	require.NoError(t, err)

	// verify only one remains
	list, err = p.List(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1, len(list))
	require.Equal(t, "study", list[0].Name)
}

func TestProfile_Apply(t *testing.T) {
	t.Run("apply existing profile", func(t *testing.T) {
		p, _ := setupTest(t)

		// create a profile
		prof := &Profile{
			Name:       "test",
			Websites:   []string{"example.com"},
			Blocklists: []string{},
			Challenges: []string{},
			Firewall:   false,
		}

		err := p.Create(t.Context(), prof)
		require.NoError(t, err)

		tmpDir := t.TempDir()

		hostsFile := filepath.Join(tmpDir, "hosts")
		hostsContent := `# Static table lookup for hostnames.
# See hosts(5) for details.
127.0.0.1        localhost
::1              localhost
`
		err = os.WriteFile(hostsFile, []byte(hostsContent), 0644)
		require.NoError(t, err)

		// override the hosts file location
		t.Setenv(envvar.SentinelHostsFile, hostsFile)

		// create new instances with the test hosts file
		cfg := &config.Config{}
		hostsMgr := hosts.New()
		fw := &mockFirewall{}
		sink := &mockSink{}

		b := blocker.New(cfg, hostsMgr, fw, sink)
		p.blocker = b
		p.hosts = hostsMgr

		err = p.Apply(t.Context(), "test", time.Hour, time.Time{})
		require.NoError(t, err)
	})

	t.Run("apply non-existent profile", func(t *testing.T) {
		p, _ := setupTest(t)

		err := p.Apply(t.Context(), "nonexistent", time.Hour, time.Time{})
		require.Error(t, err)
		require.ErrorIs(t, err, ErrNotFound)
	})
}
