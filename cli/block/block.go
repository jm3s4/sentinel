package block

import (
	"context"
	"fmt"
	"time"

	"github.com/ju4n97/sentinel/internal/blocker"
	"github.com/ju4n97/sentinel/internal/config"
	"github.com/ju4n97/sentinel/internal/feed"
	"github.com/ju4n97/sentinel/internal/firewall"
	"github.com/ju4n97/sentinel/internal/hosts"
	"github.com/urfave/cli/v3"
)

// Command exports the block command.
var Command = &cli.Command{
	Name:        "block",
	Usage:       "Block websites and blocklists",
	Description: "Blocks one or more websites or entire blocklists. Supports optional duration limits, challenge prompts, and firewall rule enforcement.",
	Flags: []cli.Flag{
		&cli.StringSliceFlag{
			Name:    "websites",
			Aliases: []string{"w"},
			Usage:   "Comma-separated list of websites to block",
		},
		&cli.StringSliceFlag{
			Name:    "blocklists",
			Aliases: []string{"b", "l"},
			Usage:   "Comma-separated list of blocklists to block.",
		},
		&cli.DurationFlag{
			Name:    "duration",
			Aliases: []string{"d"},
			Usage:   "how long to block (e.g., 1h, 30m, 2h30m)",
		},
		&cli.StringFlag{
			Name:    "until",
			Aliases: []string{"u"},
			Usage:   "block until a specific time (e.g., 17:00, 2006-01-02T15:04:05)",
		},
		&cli.BoolFlag{
			Name:    "firewall",
			Aliases: []string{"fw"},
			Usage:   "enable firewall rules to block domains at the network level",
		},
		&cli.StringSliceFlag{
			Name:    "challenge",
			Aliases: []string{"c"},
			Usage:   "Comma-separated list of challenges that need to be completed before unblocking",
		},
	},
	Action: run,
}

func run(ctx context.Context, cmd *cli.Command) error {
	websites := cmd.StringSlice("websites")
	blocklists := cmd.StringSlice("blocklists")
	durationStr := cmd.Duration("duration")
	untilStr := cmd.String("until")
	firewallEnabled := cmd.Bool("firewall")
	challenges := cmd.StringSlice("challenge")

	if len(websites) == 0 && len(blocklists) == 0 {
		return fmt.Errorf("must specify at least one website or blocklist to block")
	}

	if durationStr > 0 && untilStr != "" {
		return fmt.Errorf("cannot specify both --duration and --until")
	}

	if err := validateChallenges(challenges); err != nil {
		return err
	}

	// var until time.Time
	// if untilStr != "" {
	// 	var err error
	// 	until, err = parseUntilTime(untilStr)
	// 	if err != nil {
	// 		return fmt.Errorf("invalid --until format: %w", err)
	// 	}

	// 	if until.Before(time.Now()) {
	// 		return fmt.Errorf("--until time must be in the future")
	// 	}
	// }

	cfg := &config.Config{
		Firewall: config.FirewallConfig{
			Enabled: firewallEnabled,
		},
	}

	sink := feed.DefaultSink()
	defer sink.Close()

	hostsMgr := hosts.New()

	fw, err := firewall.New()
	if err != nil && firewallEnabled {
		if err == firewall.ErrUnsupported {
			return fmt.Errorf("firewall is not supported on this platform")
		}

		return fmt.Errorf("failed to initialize firewall: %w", err)
	}

	b := blocker.New(cfg, hostsMgr, fw, sink)

	if err := b.Block(ctx, &blocker.BlockOptions{
		Websites:   websites,
		Blocklists: blocklists,
		Until:      time.Time{},
		Duration:   durationStr,
		Firewall:   firewallEnabled,
		Challenges: challenges,
	}); err != nil {
		return fmt.Errorf("failed to block: %w", err)
	}

	return nil
}

// validateChallenges checks that all challenge types are valid.
func validateChallenges(challenges []string) error {
	validChallenges := map[string]bool{
		"random-string": true,
		"cooldown":      true,
		"password":      true,
		"email":         true,
		"time-window":   true,
		"justify":       true,
		"reminder":      true,
		"math":          true,
		"rps":           true,
		"chess":         true,
	}

	for _, c := range challenges {
		if !validChallenges[c] {
			return fmt.Errorf("invalid challenge type: %s (valid types: random-string, cooldown, password, email, time-window, justify, reminder, math, rps, chess)", c)
		}
	}

	return nil
}
