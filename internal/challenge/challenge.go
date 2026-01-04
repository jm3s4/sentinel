package challenge

import (
	"context"
	"fmt"

	"github.com/ju4n97/sentinel/internal/challenge/chess"
	"github.com/ju4n97/sentinel/internal/challenge/cooldown"
	"github.com/ju4n97/sentinel/internal/challenge/email"
	"github.com/ju4n97/sentinel/internal/challenge/justify"
	"github.com/ju4n97/sentinel/internal/challenge/math"
	"github.com/ju4n97/sentinel/internal/challenge/password"
	"github.com/ju4n97/sentinel/internal/challenge/randomstring"
	"github.com/ju4n97/sentinel/internal/challenge/reminder"
	"github.com/ju4n97/sentinel/internal/challenge/rps"
	"github.com/ju4n97/sentinel/internal/challenge/timewindow"
	"github.com/ju4n97/sentinel/internal/config"
	"github.com/ju4n97/sentinel/internal/feed"
)

// Type represents a challenge type.
type Type string

// Predefined challenge types.
const (
	RandomString Type = "random-string"
	Cooldown     Type = "cooldown"
	Password     Type = "password"
	Email        Type = "email"
	TimeWindow   Type = "time-window"
	Justify      Type = "justify"
	Reminder     Type = "reminder"
	Math         Type = "math"
	RPS          Type = "rps"
	Chess        Type = "chess"
)

// Challenge represents a challenge to be completed before unblocking.
type Challenge interface {
	Execute(ctx context.Context) error
}

// New creates a new challenge by type.
func New(t Type, cfg *config.Config, sink feed.Sink) (Challenge, error) {
	switch t {
	case RandomString:
		return randomstring.NewChallenge(cfg, sink), nil
	case Cooldown:
		return cooldown.NewChallenge(cfg, sink), nil
	case Password:
		return password.NewChallenge(cfg, sink), nil
	case Email:
		return email.NewChallenge(cfg, sink), nil
	case TimeWindow:
		return timewindow.NewChallenge(cfg, sink), nil
	case Justify:
		return justify.NewChallenge(cfg, sink), nil
	case Reminder:
		return reminder.NewChallenge(cfg, sink), nil
	case Math:
		return math.NewChallenge(cfg, sink), nil
	case RPS:
		return rps.NewChallenge(cfg, sink), nil
	case Chess:
		return chess.NewChallenge(cfg, sink), nil
	default:
		return nil, fmt.Errorf("unknown challenge type: %s", t)
	}
}
