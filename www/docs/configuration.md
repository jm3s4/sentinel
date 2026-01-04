# Configuration

Sentinel stores configuration in TOML files.

## Configuration location

- Linux/macOS: `~/.config/sentinel/`
- Windows: `%APPDATA%\sentinel\`

Directory structure:

```plain
~/.config/sentinel/
├── config.toml             # General settings
├── profiles.toml           # User-defined profiles
├── schedules.toml          # User-defined schedules
└── blocklists/             # Downloaded blocklists (auto-managed)
```

## Viewing configuration

View all configuration:

```bash
sentinel config show
```

View a specific key:

```bash
sentinel config get blocklists.update-interval
```

## Modifying configuration

Set a configuration value:

```bash
sentinel config set blocklists.update-interval "7d"
```

Edit configuration file directly:

```bash
sentinel config edit
```

This opens `config.toml` in your default editor (determined by `$EDITOR` environment variable).

## Resetting configuration

Reset all configuration to defaults:

```bash
sentinel config reset
```

This preserves blocklists and profiles but resets all custom settings.

## Configuration file format

### `config.toml`

Here's a full example config file. You can also find the JSON Schema at <https://github.com/sentinel-official/sentinel/blob/main/config.schema.json>

```toml
[blocklists]
update-interval = "7d"       # How often to update blocklists

# -- Configured blocklists --
[blocklists.sources]
stevenblack-social = "https://raw.githubusercontent.com/StevenBlack/hosts/master/alternates/social-only/hosts"
stevenblack-gambling = "https://raw.githubusercontent.com/StevenBlack/hosts/master/alternates/gambling-only/hosts"

# -- Default settings for challenges --

[challenges.random]
length = 25                     # Number of characters in random string
# Example CLI: --challenge random --challenge-random-length 25

[challenges.cooldown]
duration = "10m"                # Duration of mandatory cooldown
# Example CLI: --challenge cooldown --challenge-cooldown-duration 10m

[challenges.email]
to = ["friend1@example.com","friend2@example.com"]
cc = ["mentor@example.com"]
bcc = ["archive@example.com"]
subject = "Request to unblock websites"
body = "Please give this code to the requester: {{code}}. Here's the websites: {{websites}}. Here's the blocklists: {{blocklists}}."
code-length = 6                  # Length of one-time approval code
code-expiration = "15m"          # Code validity duration
quorum = 2                       # Minimum number of recipients that must approve
# Example CLI: --challenge email --challenge-email-to ... etc.

[challenges.schedule]
start = "2026-01-14 12:00"       # Unblock window start
end = "2026-01-14 14:00"         # Unblock window end
# Example CLI: --challenge schedule --challenge-schedule-start ... --challenge-schedule-end ...

[challenges.justify]
length = 200                     # Minimum characters required
# Example CLI: --challenge justify --challenge-justify-length 200

[challenges.reminder]
unblock-message = "Am I acting intentionally, or out of habit?"  # Customizable confirmation message
# Example CLI: --challenge reminder --challenge-reminder-text "I blocked this because it affects my focus"

[challenges.math]
questions = 3                     # Total number of questions required
difficulty = "medium"             # Default difficulty if not overridden per subject
time-limit = "30s"                # Default time limit if not overridden per subject
math-subjects = [
  "arithmetic",
  "arithmetic-addition",
  "arithmetic-subtraction",
  "arithmetic-multiplication",
  "arithmetic-division",
]
[challenges.math.time-limits]
arithmetic = "15s"        # Simple operations
number-theory = "25s"     # Primes, gcd/lcm, mod
algebra = "30s"            # Linear equations, expressions
geometry = "40s"           # Areas, lengths, angles
trigonometry = "45s"       # Triangles, trig ratios
combinatorics = "45s"      # Counting, factorials
probability = "40s"        # Numeric probability
statistics = "50s"         # Mean, median, variance
logic = "25s"              # Boolean expressions, truth tables
discrete-math = "35s"      # Sequences, sums, modular patterns
linear-algebra = "60s"     # Small matrix operations
calculus = "70s"           # Derivatives, integrals
set-theory = "30s"         # Unions, intersections, cardinality
# Example CLI usage
# sentinel block --websites reddit.com \
#   --challenge math \
#   --challenge-math-questions 3 \
#   --challenge-math-difficulty medium \
#   --challenge-math-subjects "arithmetic,algebra" \
#   --challenge-math-time-limit-arithmetic 15s
#   --challenge-math-time-limit-algebra 30s

[challenges.rps]
variant = "lizard-spock"          # Game variant: standard or lizard-spock
wins-required = 3                 # Rounds to win to unblock
# Example CLI: --challenge rps --challenge-rps-variant lizard-spock ...

[challenges.chess]
provider = "lichess"              # Online chess provider
engine = "stockfish"              # Engine to play against ()
engine-level = 3                  # Difficulty level
time-control = "5+0"              # Time control
# Example CLI: --challenge chess --challenge-chess-provider lichess ...
```

## Environment variables

Sentinel respects these environment variables:

| Variable              | Description                                                     |
| --------------------- | --------------------------------------------------------------- |
| `SENTINEL_CONFIG_DIR` | Override the Sentinel's configuration directory location        |
| `SENTINEL_HOSTS_FILE` | Override the hosts file location. Mainly used for unit testing. |
| `EDITOR`              | Editor used for `sentinel config edit`                          |

Example:

```bash
export SENTINEL_CONFIG_DIR=~/my-sentinel-config
export SENTINEL_HOSTS_FILE=/etc/hosts
export EDITOR=helix
```
