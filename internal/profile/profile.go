package profile

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ju4n97/sentinel/internal/blocker"
	"github.com/ju4n97/sentinel/internal/config"
	"github.com/ju4n97/sentinel/internal/envvar"
	"github.com/ju4n97/sentinel/internal/feed"
	"github.com/ju4n97/sentinel/internal/firewall"
	"github.com/ju4n97/sentinel/internal/hosts"
)

// Profile represents a saved blocking configuration that can be quickly applied.
type Profile struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Websites    []string  `json:"websites"`
	Blocklists  []string  `json:"blocklists"`
	Challenges  []string  `json:"challenges"`
	Firewall    bool      `json:"firewall"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Profiles manages profile operations.
type Profiles struct {
	hosts    *hosts.Hosts
	firewall firewall.Firewall
	blocker  *blocker.Blocker
	sink     feed.Sink
}

// New creates a new profile manager.
func New(
	cfg *config.Config,
	hostsMgr *hosts.Hosts,
	firewallMgr firewall.Firewall,
	sink feed.Sink,
) *Profiles {
	return &Profiles{
		hosts:    hostsMgr,
		firewall: firewallMgr,
		blocker:  blocker.New(cfg, hostsMgr, firewallMgr, sink),
		sink:     sink,
	}
}

// Create saves a new profile.
func (p *Profiles) Create(ctx context.Context, prof *Profile) error {
	profiles, err := p.load()
	if err != nil {
		return err
	}

	for _, existing := range profiles {
		if existing.Name == prof.Name {
			return ErrAlreadyExists
		}
	}

	prof.CreatedAt = time.Now()
	prof.UpdatedAt = time.Now()

	profiles = append(profiles, prof)
	return p.save(profiles)
}

// Get retrieves a profile by name.
func (p *Profiles) Get(ctx context.Context, name string) (*Profile, error) {
	profiles, err := p.load()
	if err != nil {
		return nil, err
	}

	for _, prof := range profiles {
		if prof.Name == name {
			return prof, nil
		}
	}

	return nil, ErrNotFound
}

// List returns all profiles.
func (p *Profiles) List(ctx context.Context) ([]*Profile, error) {
	return p.load()
}

// Delete removes a profile.
func (p *Profiles) Delete(ctx context.Context, name string) error {
	profiles, err := p.load()
	if err != nil {
		return err
	}

	filtered := make([]*Profile, 0, len(profiles))
	for _, prof := range profiles {
		if prof.Name != name {
			filtered = append(filtered, prof)
		}
	}

	if len(filtered) == len(profiles) {
		return ErrNotFound
	}

	return p.save(filtered)
}

// Apply applies a profile's configuration.
func (p *Profiles) Apply(ctx context.Context, name string, duration time.Duration, until time.Time) error {
	p.sink.Send(&feed.Message{
		Type:  feed.Section,
		Title: fmt.Sprintf("Applying profile: %s", name),
	})

	prof, err := p.Get(ctx, name)
	if err != nil {
		return err
	}

	return p.blocker.Block(ctx, &blocker.BlockOptions{
		Websites:   prof.Websites,
		Blocklists: prof.Blocklists,
		Duration:   duration,
		Until:      until,
		Firewall:   prof.Firewall,
		Challenges: prof.Challenges,
	})
}

// profilesPath returns the path to the profiles file.
func (p *Profiles) profilesPath() (string, error) {
	if v := os.Getenv(envvar.SentinelConfigDir); v != "" {
		return filepath.Join(v, "profiles.json"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(home, ".sentinel")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	return filepath.Join(dir, "profiles.json"), nil
}

// load loads saved profiles from disk.
func (p *Profiles) load() ([]*Profile, error) {
	path, err := p.profilesPath()
	if err != nil {
		return nil, fmt.Errorf("failed to get profiles path: %w", err)
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return []*Profile{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read profiles file: %w", err)
	}

	var profiles []*Profile
	if err := json.Unmarshal(data, &profiles); err != nil {
		return nil, fmt.Errorf("failed to unmarshal profiles: %w", err)
	}

	return profiles, nil
}

// save saves profiles to disk.
func (p *Profiles) save(profiles []*Profile) error {
	path, err := p.profilesPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(profiles, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
