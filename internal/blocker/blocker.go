package blocker

import (
	"context"
	"fmt"
	"time"

	"github.com/ju4n97/sentinel/internal/blocklist"
	"github.com/ju4n97/sentinel/internal/config"
	"github.com/ju4n97/sentinel/internal/feed"
	"github.com/ju4n97/sentinel/internal/firewall"
	"github.com/ju4n97/sentinel/internal/hosts"
)

// Blocker blocks and unblocks websites.
type Blocker struct {
	cfg      *config.Config
	hosts    *hosts.Hosts
	firewall firewall.Firewall
	sink     feed.Sink
}

// New creates a new blocker.
func New(
	cfg *config.Config,
	hostsMgr *hosts.Hosts,
	fw firewall.Firewall,
	sink feed.Sink,
) *Blocker {
	return &Blocker{
		cfg:      cfg,
		hosts:    hostsMgr,
		firewall: fw,
		sink:     sink,
	}
}

// BlockOptions configures what and how to block.
type BlockOptions struct {
	Websites   []string
	Blocklists []string
	Duration   time.Duration
	Until      time.Time
	Firewall   bool
	Challenges []string
}

// Block blocks websites and/or blocklists.
func (b *Blocker) Block(ctx context.Context, opts *BlockOptions) error {
	b.sink.Send(&feed.Message{
		Type:  feed.Section,
		Title: "Blocking websites",
	})

	domains, err := b.resolveDomains(ctx, opts.Websites, opts.Blocklists)
	if err != nil {
		return fmt.Errorf("failed to resolve domains: %w", err)
	}

	var expiresAt time.Time
	if !opts.Until.IsZero() {
		expiresAt = opts.Until
	} else if opts.Duration > 0 {
		expiresAt = time.Now().Add(opts.Duration)
	}

	b.sink.Send(&feed.Message{
		Type: feed.Info,
		Text: fmt.Sprintf("Adding %d domain(s) to hosts file...", len(domains)),
	})

	if err := b.hosts.Add(ctx, domains); err != nil {
		return fmt.Errorf("add hosts: %w", err)
	}

	useFirewall := opts.Firewall || b.cfg.Firewall.Enabled
	if useFirewall {
		if b.firewall.IsSupported() {
			b.sink.Send(&feed.Message{
				Type: feed.Info,
				Text: "Adding firewall rules...",
			})

			if err := b.firewall.Block(ctx, domains); err != nil {
				return fmt.Errorf("firewall: %w", err)
			}
		}
	}

	when := "indefinitely"
	if !expiresAt.IsZero() {
		when = "until " + expiresAt.Format("15:04")
	}

	b.sink.Send(&feed.Message{
		Type: feed.Success,
		Text: fmt.Sprintf("Blocked %d domain(s) %s", len(domains), when),
	})

	return nil
}

// UnblockOptions configures what to unblock.
type UnblockOptions struct {
	Websites   []string
	Blocklists []string
}

// Unblock removes blocking for websites and/or blocklists.
func (b *Blocker) Unblock(ctx context.Context, opts UnblockOptions) error {
	b.sink.Send(&feed.Message{
		Type:  feed.Section,
		Title: "Unblocking websites",
	})

	b.sink.Send(&feed.Message{
		Type: feed.Info,
		Text: "Completing challenges...",
	})

	domains, err := b.resolveDomains(ctx, opts.Websites, opts.Blocklists)
	if err != nil {
		return fmt.Errorf("failed to resolve domains: %w", err)
	}

	b.sink.Send(&feed.Message{
		Type: feed.Info,
		Text: fmt.Sprintf("Removing %d domain(s) from hosts file...", len(domains)),
	})

	if err := b.hosts.Remove(ctx, domains); err != nil {
		return fmt.Errorf("remove hosts: %w", err)
	}

	if b.firewall.IsSupported() {
		b.sink.Send(&feed.Message{
			Type: feed.Info,
			Text: "Removing firewall rules...",
		})

		if err := b.firewall.Unblock(ctx, domains); err != nil {
			return fmt.Errorf("firewall: %w", err)
		}
	}

	b.sink.Send(&feed.Message{
		Type: feed.Success,
		Text: fmt.Sprintf("Unblocked %d domain(s)", len(domains)),
	})

	return nil
}

// resolveDomains resolves websites and blocklists to a flat list of domains.
func (b *Blocker) resolveDomains(ctx context.Context, websites, blocklists []string) ([]string, error) {
	domains := make([]string, 0, len(websites))
	domains = append(domains, websites...)

	if len(blocklists) > 0 {
		b.sink.Send(&feed.Message{
			Type: feed.Info,
			Text: fmt.Sprintf("Resolving %d blocklist(s)...", len(blocklists)),
		})

		for _, blocklistID := range blocklists {
			bl := blocklist.New(b.cfg)

			blDomains, err := bl.GetDomains(ctx, blocklistID)
			if err != nil {
				return nil, fmt.Errorf("blocklist %s: %w", blocklistID, err)
			}

			domains = append(domains, blDomains...)
		}
	}

	return domains, nil
}
