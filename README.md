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

[**Website**](https://sentinel.ju4n97.workers.dev) · [**Documentación**](https://sentinel.ju4n97.workers.dev/docs) · [**Community blocklists**](https://sentinel.ju4n97.workers.dev/docs/blocklists)

Sentinel is a cross-platform, system-level website blocker for Linux, macOS, and Windows. It modifies your OS hosts file (with optional firewall enforcement), integrates community-maintained blocklists, supports scheduling, focus sessions, and unblock challenges. It's great for deep focus, building habits, and safe browsing.

## Installation

See [installation docs](https://sentinel.ju4n97.workers.dev/docs/installation) for instructions.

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

## Features

- System-level blocking across all browsers and applications
- Cross-platform support (Linux, macOS, Windows)
- Supports community-maintained blocklists and custom blocklists for comprehensive coverage with low effort
- Unblock challenges (time delays, email approval, passwords, math problems, chess)
- Scheduled blocking with cron support
- Pomodoro focus sessions
- Profile system for quick configuration switching
- Optional firewall layer for stronger enforcement
- Protection mode to prevent tampering

## Sentinel vs alternatives

See [Sentinel vs alternatives](https://sentinel.dev/docs/mics/sentinel-vs-alternatives) for a comparison of Sentinel against other projects.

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
