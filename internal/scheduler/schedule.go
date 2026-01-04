package scheduler

import (
	"time"

	"github.com/ju4n97/sentinel/internal/challenge"
)

// Schedule represents a rule for automatic blocking based on time.
type Schedule struct {
	ID              string
	Name            string
	Websites        []string
	Blocklists      []string
	Start           string
	End             string
	Days            []string
	Dates           []string
	Cron            string
	Enabled         bool
	Challenges      []challenge.Challenge
	FirewallEnabled bool
	CreatedAt       time.Time
	NextRunAt       time.Time
}
