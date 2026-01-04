package profile

import (
	"time"

	"github.com/ju4n97/sentinel/internal/challenge"
)

// Profile represents a saved blocking configuration that can be quickly applied.
type Profile struct {
	Name            string
	Description     string
	Websites        []string
	Blocklists      []string
	Challenges      []challenge.Challenge
	FirewallEnabled bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
