# Introduction

Sentinel is a cross-platform command-line tool for blocking websites at the system level. It enforces blocks by modifying the operating system's hosts file and optionally adding firewall rules, ensuring restrictions apply across all browsers and applications.

## The landscape

Website blocking tools have evolved differently across platforms.

Windows and macOS have mature commercial options like Cold Turkey, Freedom, and FocusMe. These tools offer graphical interfaces, cross-device sync, and usage analytics. Most require subscriptions or one-time payments and are closed-source.

Linux has no equivalent. Users manually edit `/etc/hosts`, write shell scripts, or rely on browser extensions like LeechBlock NG—which work but can be bypassed by switching browsers or disabling the extension.

For free and open-source options, SelfControl (Mac-only) and LeechBlock NG (browser-only) exist but with significant constraints: no scheduling or accountability features, and limited enforcement.

## What Sentinel provides

### Full Linux support

Sentinel brings feature-complete website blocking to Linux with the same capabilities available on macOS and Windows. No manual hosts file editing, no per-browser setup.

### Advanced accountability

Beyond passwords and time delays, Sentinel offers email approvals (requiring codes from trusted contacts), math challenges, chess games against engines, written justifications, and the ability to stack multiple challenges. These mechanisms add deliberate friction to interrupt impulsive unblocking.

### Built-in community blocklists

StevenBlack, OISD, EnergizedProtection, 1Hosts, and Dan Pollock's lists are integrated with automatic updates. Block entire categories: Social media, fake news, gambling, pornography, malware, and more without manual curation.

### Command-line automation

Every action is exposed as a CLI command. Schedule blocks via cron, script focus sessions, integrate with systemd, or build custom workflows. No clicking through interfaces.

## Design principles

- System-level enforcement makes blocks apply uniformly across browsers and applications, not just a single extension.
- Accountability mechanisms create friction with time delays, external approvals, cognitive challenges to interrupt automatic override behavior.
- Scriptability exposes every feature through CLI commands, making Sentinel composable with existing workflows.
- Privacy through local storage, no accounts, and open source code that can be audited.
- Community resources reduce manual work by integrating maintained blocklists.
