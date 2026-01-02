# Unblock challenges

Unblock challenges add friction to the unblocking process. This friction is intentional. It slows down impulsive behavior, interrupts automatic patterns, and adds accountability.

Challenges are configured at block time and enforced every time unblocking is attempted.

## No challenge (default)

Unblocking happens immediately without friction.

```bash
sentinel block --websites reddit.com
```

When trying to unblock:

```bash
sentinel unblock --websites reddit.com
```

This completes immediately.

## Random text

Requires typing a randomly generated string quickly, which can change unpredictably at random intervals. This can be extremely annoying, but is effective for breaking impulse loops by forcing time and distance between intent and action.

```bash
sentinel block --websites reddit.com --challenge random --challenge-random-length 25
```

When trying to unblock:

```bash
sentinel unblock --websites reddit.com
```

```plain
[Challenge > Random]
To unblock, type this exact text: Kj8#mP2qR9!vL4xW3nT7yH5bN
> _
```

## Cooldown

Introduces a mandatory cooldown before unblocking is allowed. This is effective for breaking impulse loops by forcing time and distance between intent and action.

```bash
sentinel block --websites reddit.com --challenge cooldown --challenge-cooldown-duration 10m
```

When trying to unblock:

```bash
sentinel unblock --websites reddit.com
```

```plain
[Challenge > Cooldown]
Unblocking requested at 14:32
You must wait 10 minutes before unblocking.
Remaining: 9:47
(Press Ctrl+C to cancel and keep the block active)
```

## Password

Protects the unblock action with a password. For this to be effective, the password should not be known. Have someone else set it, or store it somewhere deliberately inaccessible.

```bash
sentinel block --websites reddit.com --challenge password
```

```plain
[Challenge > Password]
Enter unblock password: ********
Confirm password: ********
Password set. Write it down if needed. You won't be able to recover it.
```

When trying to unblock:

```bash
sentinel unblock --websites reddit.com
```

```plain
Enter unblock password: ********
```

## Email approval

Requires approval from one or more trusted contacts. Sentinel sends them a one-time unblock code, which must be entered to proceed. This is designed for high-stakes blocks where accountability matters.

::: warning IMPORTANT
By default, Sentinel respects your privacy by not sharing what is being blocked or why. To include this context in the email, use these placeholders in your custom message:

```plain
{{websites}} - list of websites requested for unblock  
{{blocklists}} - affected blocklists  
{{code}} - the one-time approval code
```

---

```plain
Bob is requesting to unblock the following websites: {{websites}}

And the following blocklists: {{blocklists}}

If you approve this, please give Bob this code: {{code}}.
```

:::

::: tip
Multiple recipients are supported using To, CC, and BCC.
:::

```bash
sentinel block --websites reddit.com \
  --challenge email \
  --challenge-email-to friend1@example.com,friend2@example.com \
  --challenge-email-cc mentor@example.com \
  --challenge-email-bcc archive@example.com \
  --challenge-email-subject "Bob wants to unblock Reddit again" \
  --challenge-email-body "Please DON'T send me this code: {{code}}" \
  --challenge-email-code-length 6 \
  --challenge-email-code-expiration 15m \
  --challenge-email-quorum 2
```

When trying to unblock:

```bash
sentinel unblock --websites reddit.com
```

```plain
[Challenge > Email]
Subject: Bob wants to unblock Reddit again
To: friend1@example.com, friend2@example.com
CC: mentor@example.com
BCC: archive@example.com
Enter 6-digit code: _
```

## Time window (schedule)

Allows unblocking only during specific time windows defined by start and end timestamps. This is useful for routines, boundaries, and controlled access (for example, specific hours on a given day).

```bash
sentinel block --websites reddit.com --challenge schedule --challenge-schedule-start "2026-01-14 12:00" --challenge-schedule-end "2026-01-14 14:00"
```

This allows unblocking only between 12:00 and 14:00 on January 14th, 2026. If you attempt to unblock outside this window, it will be denied.

When trying to unblock:

```bash
sentinel unblock --websites reddit.com
```

```plain
[Challenge > Schedule]
Unblocking is not allowed at this time. Next unblock window: 2026-01-14 12:00 to 2026-01-14 14:00
```

## Written justification

Requires writing a short explanation before unblocking. The justification is saved locally for review. This challenge is designed for accountability rather than restriction.

```bash
sentinel block --websites reddit.com --challenge justify --challenge-justify-length 200
```

When trying to unblock:

```bash
sentinel unblock --websites reddit.com
```

```plain
[Challenge > Justify]
Please provide a brief justification for unblocking:
(Minimum 200 characters, saved to ~/.sentinel/logs/justifications.log)
> _
```

## Past-self reminder

Displays a message you wrote when blocking and requires acknowledgment before unblocking. This challenge encourages reflection and reinforces your original intent.

```bash
sentinel block --websites reddit.com --challenge reminder --challenge-reminder-text "I blocked this because it affects my focus"
```

When trying to unblock:

```bash
sentinel unblock --websites reddit.com
```

```plain
[Challenge > Reminder]
Your past self wrote:
"I blocked this because it affects my focus"
Type "Am I acting intentionally, or out of habit?" to confirm and unblock: _
```

You can customize the confirmation message in the config:

```toml
[challenges.reminder]
unblock-message = "I WILL REGRET THIS"        # Default: "Am I acting intentionally, or out of habit?"
```

## Math challenge

Requires solving one or more math problems correctly before unblocking. Problems are generated dynamically and must be solved exactly. Any incorrect answer fails the challenge.

```bash
sentinel block --websites reddit.com \
  --challenge math \
  --challenge-math-questions 3 \
  --challenge-math-difficulty medium \
  --challenge-math-subjects "arithmetic,algebra" \
  --challenge-math-time-limit 20s
```

When trying to unblock:

```bash
sentinel unblock --websites reddit.com
```

```plain
Challenge: Math (3 correct answers required)
You have 20 seconds per question.

Q1: ((37 × 14) − 89) ÷ 7 = _
Q2: If 3x − 7 = 20, what is x? _
Q3: Let a = 5² − 9, b = a × 4 − 6. What is b? _
```

## Rock-Paper-Scissors

Play Rock-Paper-Scissors against Sentinel's RNG. A configurable number of rounds must be won before unblocking. [Rock-Paper-Scissors-Lizard-Spock variant](https://en.wikipedia.org/wiki/Rock_paper_scissors#Additional_weapons) is also supported.

```bash
sentinel block --websites reddit.com \
  --challenge rps \
  --challenge-rps-variant lizard-spock \
  --challenge-rps-wins-required 3
```

When trying to unblock:

```bash
sentinel unblock --websites reddit.com
```

```plain
[Challenge > Rock-Paper-Scissors (Lizard-Spock)]
First to 3 wins unblocks.

Round 1:
Choose one: rock, paper, scissors, lizard, spock
> spock
> Sentinel chose scissors.
> You win.

Round 2:
> _
```

## Chess

Requires beating a chess engine on [Lichess](https://lichess.org/).

```bash
sentinel block --websites reddit.com \
  --challenge chess \
  --challenge-chess-provider lichess \  
  --challenge-chess-engine stockfish \
  --challenge-chess-engine-level 3 \
  --challenge-chess-time-control "5+0"
```

When trying to unblock:

```bash
sentinel unblock --websites reddit.com
```

```plain
[Challenge > Chess]
  Play this game and win to unblock:
    - White: https://lichess.org/XXXXX?color=white
    - Black: https://lichess.org/XXXXX?color=black
Press Ctrl+Click or open in browser
After game ends, Sentinel will fetch result automatically.
```

## Combining challenges

Challenges can be stacked. When multiple challenges are configured, all must be completed in order before unblocking succeeds.

```bash
sentinel block --websites reddit.com \
  --challenge random,delay,email \
  --challenge-delay-duration 10m \
  --challenge-email-to friend@example.com
```

When trying to unblock:

```bash
sentinel unblock --websites reddit.com
```

```bash
Challenge 1: random ✔
Challenge 2: delay ✔
Challenge 3: email ✔
Unblocked reddit.com successfully
```
