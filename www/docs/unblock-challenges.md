# Unblock challenges

Unblock challenges add friction to the unblocking process. This friction is intentional. It slows down impulsive behavior, interrupts automatic patterns, and adds accountability.

Challenges are configured at block time and enforced every time unblocking is attempted.

## Default (no challenge)

Unblocking happens immediately without friction.

**Configuration:**

```bash
sentinel block --websites example.com
```

**Output:**

When attempting to unblock:

```bash
sentinel unblock --websites example.com
```

```plain
unblock
  Websites: example.com
  Status: unblocked
```

## Random string

Requires typing a randomly generated string quickly. The string can change unpredictably at random intervals, forcing you to act fast or start over. This challenge is effective for breaking impulse loops by demanding both focus and speed, creating significant friction between intent and action. The unpredictability prevents you from planning ahead or gaming the system.

**Configuration:**

```bash
sentinel block --websites example.com \
  --challenge random-string \
  --challenge-random-string-length 25  
```

**Options:**

[See CLI reference](../reference/cli.md#challenge-random-string)

**Output:**

When attempting to unblock:

```bash
sentinel unblock --websites example.com
```

```plain
● random-string challenge
    Type this exactly: Kj8#mP2qR9!vL4xW3nT7yH5bN    
   
> _
```

## Cooldown

Enforces a mandatory cooldown period before unblocking is allowed. This challenge is effective for breaking impulse loops by forcing time and distance between intent and action. During the cooldown, you must wait without any option to bypass it, creating space for reflection and reconsideration.

**Configuration:**

```bash
sentinel block --websites example.com \
  --challenge cooldown \
  --challenge-cooldown-duration 10m
```

**Options:**

[See CLI reference](../reference/cli.md#challenge-cooldown)

**Output:**

When attempting to unblock:

```bash
sentinel unblock --websites example.com
```

```plain
● cooldown challenge
    Requested: 14:32:08
    Duration: 10m
    Remaining: 9m47s [░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░] 2%

    Ctrl+C to abort
```

## Password

Protects the unblock action with a password. For this challenge to be effective, the password should not be known to you. Have someone else set it, or store it somewhere deliberately inaccessible (like a locked note that requires another device to access). This creates strong accountability and ensures you must make a deliberate, effortful choice to unblock.

**Configuration:**

```bash
sentinel block --websites example.com --challenge password
```

```plain
● password challenge
    Enter unblock password: ********
    Confirm password: ********
   
Password set. Write it down if needed. You won't be able to recover it.
```

**Options:**

[See CLI reference](../reference/cli.md#challenge-password)

**Output:**

When attempting to unblock:

```bash
sentinel unblock --websites example.com
```

```plain
● password challenge
    Enter unblock password: _
```

## Email approval

Requires approval from one or more trusted contacts. Sentinel sends them a one-time unblock code via email, which must be entered to proceed. This challenge is designed for high-stakes blocks where accountability matters most. By default, Sentinel does not disclose what is being unblocked or why. If you want to include this context, you can reference it explicitly using placeholders in your custom email body.

**Placeholder rendering formats:**

By default, list placeholders are rendered as comma-separated values. You can control formatting with modifiers:

```plain
{{websites}} or {{websites|comma}} - comma-separated (default)
{{websites|lines}}                 - one item per line
{{websites|markdown}}              - Markdown list
{{websites|html}}                  - HTML list
```

**Configuration:**

```bash
sentinel block --websites example.com \
  --challenge email \
  --challenge-email-to friend@example.com \
  --challenge-email-subject "Unblock approval needed" \
  --challenge-email-body "Please share this code if you approve: {{code}}"
```

**Options:**

[See CLI reference](../reference/cli.md#challenge-email)

**Output:**

When attempting to unblock:

```bash
sentinel unblock --websites example.com
```

```plain
● email challenge
    Subject: Unblock approval needed
    To: friend@example.com

    Email sent. Enter 6-digit code: _
```

## Time window

Applies a time-bounded rule to unblocking. A time window defines when unblocking is allowed or denied, depending on its mode. Use `allow` mode to restrict unblocking to specific time periods (like work hours), or use `deny` mode to create curfews (like blocking unblocks during evenings or weekends).

**Configuration:**

```bash
sentinel block --websites example.com \
  --challenge time-window \
  --challenge-time-window-mode allow \
  --challenge-time-window-start "2026-01-14 12:00" \
  --challenge-time-window-end "2026-01-14 14:00"
```

**Options:**

[See CLI reference](../reference/cli.md#challenge-time-window)

**Output:**

**Allow mode (outside window):**

```bash
sentinel unblock --websites example.com
```

```plain
● time-window challenge
    Mode: allow
    Window: 2026-01-14 12:00 to 2026-01-14 14:00
    Status: outside allowed window
    
    Unblocking denied. Try again during the allowed window.
```

**Deny mode (inside window):**

```bash
sentinel unblock --websites example.com
```

```plain
● time-window challenge
    Mode: deny
    Window: 2026-01-14 22:00 to 2026-01-15 06:00
    Status: inside denied window
    
    Unblocking denied. Try again after the window ends.
```

## Justify

Requires writing a short justification before unblocking. The justification is saved locally to a log file for later review. This challenge is designed for accountability rather than restriction; it creates a record of your decisions and encourages reflection on whether unblocking is truly necessary. Reviewing your justifications over time can reveal patterns in your behavior.

**Configuration:**

```bash
sentinel block --websites example.com \
  --challenge justify \
  --challenge-justify-min-length 200
```

**Options:**

[See CLI reference](../reference/cli.md#challenge-justify)

**Output:**

When attempting to unblock:

```bash
sentinel unblock --websites example.com
```

```plain
● justify challenge
    Why do you need to unblock this?
    Minimum length: 200 characters
    Will be saved to: ~/.sentinel/logs/justifications.log
   
> _
```

## Past-self reminder

Displays a message you wrote when blocking the site and requires acknowledgment before unblocking. This challenge encourages reflection by confronting you with your original intent: why you blocked the site in the first place.

**Configuration:**

```bash
sentinel block --websites example.com \
  --challenge reminder \
  --challenge-reminder-text "I blocked this because it affects my focus and steals hours of study."
```

**Options:**

[See CLI reference](../reference/cli.md#challenge-reminder)

**Output:**

When attempting to unblock:

```bash
sentinel unblock --websites example.com
```

```plain
● reminder challenge
    Your past self wrote:
    
    "I blocked this because it affects my focus and steals hours of study."
    
    Type the following to confirm: I understand and still want to proceed
   
> _
```

## Math Challenge

Requires solving one or more math problems correctly before unblocking. Problems are generated dynamically based on difficulty level and subject areas. Any incorrect answer fails the challenge entirely. This challenge works by demanding cognitive engagement, which disrupts automatic behavior and forces you into an analytical mindset that's incompatible with impulsive actions.

**Configuration:**

```bash
sentinel block --websites example.com \
  --challenge math \
  --challenge-math-questions 3 \
  --challenge-math-difficulty medium \
  --challenge-math-subjects "arithmetic,algebra"
```

**Options:**

[See CLI reference](../reference/cli.md#challenge-math)

**Output:**

When attempting to unblock:

```bash
sentinel unblock --websites example.com
```

```plain
● math challenge
    Questions: 3
    Difficulty: medium
    Time limit: 30s per question
    
    Q1: ((37 × 14) − 89) ÷ 7 = _
```

## Rock-Paper-Scissors

Play Rock-Paper-Scissors against Sentinel's RNG. A configurable number of rounds must be won before unblocking. This challenge introduces randomness and unpredictability. You cannot reliably plan when you'll be able to unblock, which breaks habitual patterns. The Lizard-Spock variant increases complexity and reduces the chance of quick wins.

**Configuration:**

```bash
sentinel block --websites example.com \
  --challenge rps \
  --challenge-rps-wins-required 3 \
  --challenge-rps-variant standard
```

**Options:**

[See CLI reference](../reference/cli.md#challenge-rps)

**Output:**

When attempting to unblock:

```bash
sentinel unblock --websites example.com
```

```plain
● rock-paper-scissors challenge
   Variant: standard
   Wins required: 3
   
   Round 1:
   Choose: rock, paper, scissors
> rock
   Sentinel chose: scissors
   You win! (1/3)
   
   Round 2:
> _
```

## Chess

Requires beating a chess engine on [Lichess](https://lichess.org/) before unblocking. Sentinel creates a game, provides you with the URL, and monitors the result. You must win the game. Draws and losses don't count. This challenge is effective for significant friction because chess games take time (even blitz or bullet).

**Configuration:**

```bash
sentinel block --websites example.com \
  --challenge chess \
  --challenge-chess-platform lichess \
  --challenge-chess-engine stockfish \
  --challenge-chess-engine-level 3 \
  --challenge-chess-time-control "5+0"
```

**Options:**

[See CLI reference](../reference/cli.md#challenge-chess)

**Output:**

When attempting to unblock:

```bash
sentinel unblock --websites example.com
```

```plain
● chess challenge
    Platform: Lichess
    Engine: Stockfish (Level 3)
    Time control: 5+0
    Color: white
    
    Game created: https://lichess.org/Ab12cD34
    Play your game. Sentinel will check the result automatically.
    
    Waiting for game completion...
```

## Combining challenges

Challenges can be stacked. When multiple challenges are configured, all must be completed in the exact sequence before unblocking succeeds. This creates compound friction that's significantly more effective than any single challenge. The order of execution matches the order specified in the `--challenge` flag.

**Configuration:**

```bash
sentinel block --websites example.com \
  --challenge cooldown,random-string,email \
  --challenge-cooldown-duration 10m \
  --challenge-random-string-length 30 \
  --challenge-email-to friend@example.com
```

**Output:**

When attempting to unblock:

```bash
sentinel unblock --websites example.com
```

```plain
● cooldown challenge (1/3)
    Requested: 14:32:08
    Duration: 10m
    Remaining: 9m47s [░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░] 2%
    
    Ctrl+C to abort
```

After cooldown completes:

```plain
● random-string challenge (2/3)
    Type this exactly: Kj8#mP2qR9!vL4xW3nT7yH5bN4pQ6r
   
> [correct input]

● email challenge (3/3)
    Subject: Unblock approval requested
    To: friend@example.com
    
    Email sent. Enter 6-digit code: _
```

After all challenges complete:

```plain
● unblock complete
    Websites: example.com
    Challenges passed: 3/3
    Status: unblocked
```
