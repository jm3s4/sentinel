package config

import (
	"context"
	"time"
)

// Loader defines the interface for loading configuration.
type Loader interface {
	// Load reads configuration from disk.
	Load(ctx context.Context) (*Config, error)
}

// Saver defines the interface for saving configuration.
type Saver interface {
	// Save writes configuration to disk.
	Save(ctx context.Context, config *Config) error
}

// Resetter defines the interface for resetting configuration.
type Resetter interface {
	// Reset restores default configuration.
	Reset(ctx context.Context) error
}

// Config represents the Sentinel configuration.
type Config struct {
	// Blocklists contains configuration for blocklist management.
	Blocklists BlocklistsConfig

	// Challenges contains default settings for various challenge types.
	Challenges ChallengesConfig

	// Firewall contains firewall-related settings.
	Firewall FirewallConfig

	// Daemon contains settings for the background daemon.
	Daemon DaemonConfig
}

// BlocklistsConfig configures blocklist behavior.
type BlocklistsConfig struct {
	// UpdateInterval is how often to check for blocklist updates.
	UpdateInterval time.Duration

	// Sources maps blocklist IDs to their URLs.
	Sources map[string]string

	// AutoUpdate enables automatic blocklist updates.
	AutoUpdate bool
}

// ChallengesConfig contains default settings for all challenge types.
type ChallengesConfig struct {
	RandomString RandomStringChallengeConfig
	Cooldown     CooldownChallengeConfig
	Password     PasswordChallengeConfig
	Email        EmailChallengeConfig
	TimeWindow   TimeWindowChallengeConfig
	Justify      JustifyChallengeConfig
	Reminder     ReminderChallengeConfig
	Math         MathChallengeConfig
	RPS          RPSChallengeConfig
	Chess        ChessChallengeConfig
}

// RandomStringChallengeConfig configures the random text challenge.
type RandomStringChallengeConfig struct {
	// Length is the number of characters in the random string.
	Length int

	// Charset is the character set to use for the random string.
	Charset string
}

// CooldownChallengeConfig configures the cooldown challenge.
type CooldownChallengeConfig struct {
	// Duration is the mandatory wait time before unblocking.
	Duration time.Duration
}

// PasswordChallengeConfig configures the password challenge.
type PasswordChallengeConfig struct {
	// Length is the minimum number of characters required.
	Length int

	// RequireLowercase indicates whether lowercase letters are required.
	RequireLowercase bool

	// RequireUppercase indicates whether uppercase letters are required.
	RequireUppercase bool

	// RequireNumeric indicates whether numbers are required.
	RequireNumeric bool

	// RequireSpecial indicates whether special characters are required.
	RequireSpecial bool
}

// EmailChallengeConfig configures the email approval challenge.
type EmailChallengeConfig struct {
	// To is the list of primary recipients.
	To []string

	// CC is the list of CC recipients.
	CC []string

	// BCC is the list of BCC recipients.
	BCC []string

	// Subject is the email subject line.
	Subject string

	// Body is the email body template.
	// Supports the following placeholders:
	//   - {{code}}
	//   - ({{websites}}
	//   - {{blocklists}}
	Body string

	// CodeLength is the length of the one-time approval code.
	CodeLength int

	// CodeExpiration is how long the approval code is valid.
	CodeExpiration time.Duration

	// Quorum is the minimum number of recipients that must approve.
	Quorum int
}

// TimeWindowMode is the mode for the time window challenge.
type TimeWindowMode string

const (
	// TimeWindowModeAllow restricts unblocking to specific time periods.
	TimeWindowModeAllow TimeWindowMode = "allow"

	// TimeWindowModeDeny restricts unblocking during specific time periods.
	TimeWindowModeDeny TimeWindowMode = "deny"
)

// TimeWindowChallengeConfig configures the time window challenge.
type TimeWindowChallengeConfig struct {
	// Mode is the mode for the time window challenge.
	Mode TimeWindowMode

	// Start is when the unblock window begins.
	Start time.Time

	// End is when the unblock window closes.
	End time.Time
}

// JustifyChallengeConfig configures the written justification challenge.
type JustifyChallengeConfig struct {
	// MinLength is the minimum number of characters required.
	MinLength int

	// MaxLength is the maximum number of characters allowed.
	MaxLength int
}

// ReminderChallengeConfig configures the past-self reminder challenge.
type ReminderChallengeConfig struct {
	// Text is the confirmation text the user must type.
	Text string
}

// MathSubject is the subject of the math challenge.
type MathSubject string

// Math subjects supported by the math challenge.
const (
	MathSubjectArithmetic               MathSubject = "arithmetic"
	MathSubjectArithmeticAddition       MathSubject = "arithmetic-addition"
	MathSubjectArithmeticSubtraction    MathSubject = "arithmetic-subtraction"
	MathSubjectArithmeticMultiplication MathSubject = "arithmetic-multiplication"
	MathSubjectArithmeticDivision       MathSubject = "arithmetic-division"
)

// MathChallengeConfig configures the math problem challenge.
type MathChallengeConfig struct {
	// Questions is the number of problems to solve.
	Questions int

	// Difficulty is the default difficulty level.
	Difficulty string

	// TimeLimit is the default time limit for all questions.
	TimeLimit time.Duration

	// TimeLimitArithmetic is an override for the default time limit for arithmetic questions.
	TimeLimitArithmetic time.Duration

	// TimeLimitArithmeticAddition is an override for the default time limit for addition questions.
	TimeLimitArithmeticAddition time.Duration

	// TimeLimitArithmeticSubtraction is an override for the default time limit for subtraction questions.
	TimeLimitArithmeticSubtraction time.Duration

	// TimeLimitArithmeticMuliplication is an override for the default time limit for multiplication questions.
	TimeLimitArithmeticMuliplication time.Duration

	// TimeLimitArithmeticDivision is an override for the default time limit for division questions.
	TimeLimitArithmeticDivision time.Duration

	// Subjects is the list of math subjects to include.
	Subjects []MathSubject

	// TimeLimits maps the math subjects to custom time limits.
	TimeLimits map[string]time.Duration
}

// RPSVariant represents a Rock-Paper-Scissors variant.
type RPSVariant string

const (
	// RPSVariantStandard is the standard variant (https://enwikipediaorg/wiki/Rock_paper_scissors).
	RPSVariantStandard RPSVariant = "standard"

	// RPSVariantLizardSpock is the lizard-spock variant (https://enwikipediaorg/wiki/Rock_paper_scissors#Additional_weapons).
	RPSVariantLizardSpock RPSVariant = "lizard-spock"
)

// RPSChallengeConfig configures the Rock-Paper-Scissors challenge.
type RPSChallengeConfig struct {
	// Variant is the game variant.
	Variant RPSVariant

	// WinsRequired is the number of rounds to win.
	WinsRequired int
}

// ChessChallengeConfig configures the chess challenge.
type ChessChallengeConfig struct {
	// Provider is the chess platform provider ("lichess").
	Provider string

	// Engine is the chess engine to play against.
	Engine string

	// EngineLevel is the difficulty level (1-8).
	EngineLevel int

	// TimeControl is the chess time control (eg, "1+0", "5+0", "5+2", etc).
	TimeControl string
}

// FirewallConfig configures firewall behavior.
type FirewallConfig struct {
	// Enabled determines if firewall rules should be added by default
	Enabled bool
}

// DaemonConfig configures the background daemon.
type DaemonConfig struct {
	// CheckInterval is how often to check for schedule triggers
	CheckInterval time.Duration

	// LogFile is where daemon logs should be written
	LogFile string
}
