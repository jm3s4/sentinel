package randomstring

import (
	"context"

	"github.com/ju4n97/sentinel/internal/config"
	"github.com/ju4n97/sentinel/internal/feed"
)

// Challenge represents a random string challenge.
type Challenge struct {
	cfg  *config.Config
	sink feed.Sink
}

// NewChallenge creates an instance of Challenge.
func NewChallenge(cfg *config.Config, sink feed.Sink) *Challenge {
	return &Challenge{
		cfg:  cfg,
		sink: sink,
	}
}

// Execute implements [challenge.Challenge].
func (c *Challenge) Execute(ctx context.Context) error {
	panic("unimplemented")
}
