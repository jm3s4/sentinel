# CLI Reference

## CLI interface - sentinel

Sentinel is a cross-platform system-level website blocker for Linux, macOS, and Windows. Supports blocklists, scheduling, focus sessions, and unblock challenges.

command-line tool for blocking websites and managing focus sessions.

Usage:

```bash
sentinel [COMMAND] [COMMAND FLAGS] [ARGUMENTS...]
```

### `version` command

Show detailed version information.

Usage:

```bash
sentinel [GLOBAL FLAGS] version [ARGUMENTS...]
```

### `block` command

Block websites and blocklists.

Blocks one or more websites or entire blocklists. Supports optional duration limits, challenge prompts, and firewall rule enforcement.

Usage:

```bash
sentinel [GLOBAL FLAGS] block [COMMAND FLAGS] [ARGUMENTS...]
```

The following flags are supported:

| Name                            | Description                                                                    | Type     | Default value | Environment variables |
|---------------------------------|--------------------------------------------------------------------------------|----------|:-------------:|:---------------------:|
| `--websites="…"` (`-w`)         | Comma-separated list of websites to block                                      | string   |               |        *none*         |
| `--blocklists="…"` (`-b`, `-l`) | Comma-separated list of blocklists to block                                    | string   |               |        *none*         |
| `--duration="…"` (`-d`)         | how long to block (e.g., 1h, 30m, 2h30m)                                       | duration |     `0s`      |        *none*         |
| `--until="…"` (`-u`)            | block until a specific time (e.g., 17:00, 2006-01-02T15:04:05)                 | string   |               |        *none*         |
| `--firewall` (`--fw`)           | enable firewall rules to block domains at the network level                    | bool     |    `false`    |        *none*         |
| `--challenge="…"` (`-c`)        | Comma-separated list of challenges that need to be completed before unblocking | string   |               |        *none*         |
