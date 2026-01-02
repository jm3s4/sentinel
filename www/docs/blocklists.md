# Blocklists

Blocklists are curated collections of domains grouped by category. Instead of manually listing individual sites, blocklists provide comprehensive coverage with minimal configuration.

## Built-in registry

Sentinel includes a registry of community-maintained blocklists. View all available blocklists:

```bash
sentinel blocklist registry
```

### Available blocklists

| Name                   | Description                                                           |
| ---------------------- | --------------------------------------------------------------------- |
| `stevenblack-base`     | Ads, tracking, malware                                                |
| `stevenblack-social`   | Social media platforms (extension)                                    |
| `stevenblack-gambling` | Gambling and betting sites (extension)                                |
| `stevenblack-fakenews` | Fake news and misinformation (extension)                              |
| `stevenblack-porn`     | Pornographic sites (extension)                                        |
| `oisd-big`             | Ads, tracking, phishing, malware, spyware, ransomware (comprehensive) |
| `oisd-small`           | Ads, tracking, malware (lightweight)                                  |
| `oisd-nsfw`            | Pornographic and adult content                                        |
| `energized-base`       | Ads, tracking, spyware, malware                                       |
| `energized-social`     | Social media platforms (extension)                                    |
| `energized-porn`       | Pornographic sites (extension)                                        |
| `1hosts-lite`          | Ads, tracking (lightweight)                                           |
| `1hosts-pro`           | Ads, tracking, privacy threats (comprehensive)                        |
| `1hosts-porn`          | Pornographic sites (addon)                                            |
| `danpollock`           | Ads, tracking, spyware, malware, shock sites                          |

## Adding blocklists

Add a blocklist by name:

```bash
sentinel blocklist add stevenblack-social
```

Add multiple blocklists:

```bash
sentinel blocklist add stevenblack-base
sentinel blocklist add stevenblack-social
sentinel blocklist add stevenblack-gambling
```

## Using blocklists

Block using a single blocklist:

```bash
sentinel block --blocklists stevenblack-social --duration 2h
```

Block using multiple blocklists:

```bash
sentinel block --blocklists stevenblack-social,stevenblack-gambling --duration 4h
```

Combine blocklists with individual websites:

```bash
sentinel block --blocklists stevenblack-social --websites reddit.com,youtube.com --duration 3h
```

## Updating blocklists

Blocklists are cached locally after download. Update a specific blocklist:

```bash
sentinel blocklist update stevenblack-social
```

Update all blocklists:

```bash
sentinel blocklist update --all
```

## Auto-update configuration

Configure automatic update interval:

```bash
sentinel config set blocklists.update-interval 7d
```

Supported units: `s` (seconds), `m` (minutes), `h` (hours), `d` (days), `w` (weeks)

Disable auto-updates:

```bash
sentinel config set blocklists.update-interval 0
```

## Managing blocklists

List all installed blocklists:

```bash
sentinel list blocklists
```

Remove a blocklist:

```bash
sentinel blocklist remove stevenblack-social
```

View blocklist details:

```bash
sentinel blocklist show stevenblack-social
```

## Blocklist sources

### StevenBlack

The StevenBlack hosts project provides a unified base list (ads, tracking, malware) plus optional category extensions. Extensions are combined with the base list for comprehensive blocking.

**Base list:**

- `stevenblack-base`: Ads, tracking, malware

**Extensions** (require base list):

- `stevenblack-social`: Social media platforms
- `stevenblack-gambling`: Gambling and betting sites
- `stevenblack-fakenews`: Fake news and misinformation
- `stevenblack-porn`: Pornographic sites

**Source:** <https://github.com/StevenBlack/hosts>

### OISD

OISD (Open Internet Security Database) provides comprehensive blocklists for security and content filtering.

- `oisd-big`: Maximum coverage for ads, tracking, phishing, malvertising, malware, spyware, ransomware, cryptojacking, and telemetry
- `oisd-small`: Essential coverage for ads, tracking, and malware (lightweight alternative)
- `oisd-nsfw`: Adult and pornographic content

**Source:** <https://oisd.nl>

### Energized Protection

Energized Protection provides a base blocklist for privacy and security, plus optional extensions for specific content categories.

**Base list:**

- `energized-base`: Ads, tracking, spyware, malware

**Extensions:**

- `energized-social`: Social media platforms
- `energized-porn`: Pornographic sites

**Source:** <https://github.com/EnergizedProtection/block>

### 1Hosts

1Hosts focuses on privacy threats, ads, and tracking with different tiers based on coverage level.

- `1hosts-lite`: Lightweight ads and tracking blocking
- `1hosts-pro`: Comprehensive ads, tracking, and privacy threats
- `1hosts-porn`: Pornographic sites (separate addon)

**Source:** <https://github.com/badmojr/1Hosts>

### Dan Pollock's Hosts

A long-maintained hosts file blocking ads, tracking, spyware, malware, and shock sites.

- `danpollock`: Ads, tracking, spyware, malware, shock sites

**Source:** <https://someonewhocares.org/hosts/>

## Storage location

Downloaded blocklists are stored in:

- Linux/macOS: `~/.config/sentinel/blocklists/`
- Windows: `%APPDATA%\sentinel\blocklists\`

Each blocklist is stored as a separate file named after its identifier.

## Recommended combinations

### Parental controls

```bash
sentinel blocklist add stevenblack-base
sentinel blocklist add stevenblack-porn
sentinel blocklist add stevenblack-gambling
sentinel blocklist add oisd-nsfw
```

### Maximum privacy and security

```bash
sentinel blocklist add oisd-big
sentinel blocklist add 1hosts-pro
```

### Work focus (block social media)

```bash
sentinel blocklist add stevenblack-base
sentinel blocklist add stevenblack-social
sentinel blocklist add energized-social
```

### Lightweight blocking (minimal performance impact)

```bash
sentinel blocklist add oisd-small
sentinel blocklist add 1hosts-lite
```

## Creating custom blocklists

See [custom blocklists](/docs/advanced/custom-blocklists) guide for more information.
