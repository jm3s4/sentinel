<pre>
███████╗███████╗███╗   ██╗████████╗██╗███╗   ██╗███████╗██╗
██╔════╝██╔════╝████╗  ██║╚══██╔══╝██║████╗  ██║██╔════╝██║
███████╗█████╗  ██╔██╗ ██║   ██║   ██║██╔██╗ ██║█████╗  ██║
╚════██║██╔══╝  ██║╚██╗██║   ██║   ██║██║╚██╗██║██╔══╝  ██║
███████║███████╗██║ ╚████║   ██║   ██║██║ ╚████║███████╗███████╗
╚══════╝╚══════╝╚═╝  ╚═══╝   ╚═╝   ╚═╝╚═╝  ╚═══╝╚══════╝╚══════╝
</pre>

[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev)

---

[**Website**](https://sentinel.ju4n97.workers.dev) · [**Documentación**](https://sentinel.ju4n97.workers.dev/docs/introduction.html) · [**Community blocklists**](https://sentinel.ju4n97.workers.dev/docs/blocklists)

Sentinel is a system-level website blocker designed as a commitment and accountability tool.

It blocks websites across all browsers and applications by modifying the OS hosts file, with optional firewall enforcement. This project emphasizes friction: schedules, focus sessions, and deliberate unblock challenges that make bypassing a conscious decision rather than a reflex.

## Installation

See [installation docs](https://sentinel.ju4n97.workers.dev/docs/installation) for instructions.

## Design goals

- System-level enforcement, not browser extensions
- Local-first, no subscriptions, accounts or telemetry
- Friction over convenience
- Explicit user consent, not foolproof restriction

## Features

- Cross-platform support: Linux, macOS, Windows
- Supports community-maintained blocklists and custom blocklists
- Profiles for reusable configurations
- Scheduled blocking and focus sessions with Pomodoro
- Deliberate unblock challenges (time windows, email approvals, passwords, math problems, chess games, and more)
- Optional firewall enforcement and protection mode to avoid tampering

## Quick start

Block websites for a specific duration:

```bash
sentinel block --websites facebook.com,youtube.com --duration 30m
```

Use community blocklists:

```bash
sentinel blocklist add stevenblack-social
sentinel block --blocklist stevenblack-social --duration 2h
```

Create reusable profiles:

```bash
sentinel profile create work-mode --blocklist stevenblack-social --websites reddit.com
sentinel profile apply work-mode --duration 4h
```

Run focus sessions:

```bash
sentinel pomodoro --websites reddit.com,twitter.com --duration 25m
```

## GUI and integrations

Sentinel is primarily a CLI tool and does not ship with a built-in GUI. This decision is intentional because the project is focused on system-level enforcement, automation, and composability with existing tools like cron, systemd, scripts, aliases, etc.

To support integrations, Sentinel exposes a local REST API for its core operations. This allows other interfaces to be built on top of it, like web or native GUIs, tray apps, editor extensions, or remote controllers without coupling them to the Sentinel’s internal implementation.

For details, see the [API documentation](https://sentinel.dev/docs/api) and [Simple GUI example](https://sentinel.dev/docs/advanced/simple-gui-example).

## Documentation

- [Getting started](https://sentinel.dev/docs/getting-started)
- [Installation guide](https://sentinel.dev/docs/installation)
- [Core concepts](https://sentinel.dev/docs/core-concepts)
- [Blocklists](https://sentinel.dev/docs/blocklists)
- [Unblock challenges](https://sentinel.dev/docs/unlock-challenges)
- [Profiles](https://sentinel.dev/docs/profiles)
- [Scheduling](https://sentinel.dev/docs/scheduling)
- [Configuration](https://sentinel.dev/docs/configuration)
- [CLI reference](https://sentinel.dev/reference/cli)

## Local development

### Requirements

- [Go >= 1.25](https://go.dev/)
- [Bun](https://bun.com/) for the documentation
- [Task](https://taskfile.dev/)

```bash
git clone https://github.com/ju4n97/sentinel
cd sentinel
task install  # Requires Go >= 1.25 and Task
task --list
```

## License

[MIT](LICENSE)
