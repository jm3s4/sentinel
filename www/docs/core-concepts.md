# Core concepts

## System-level blocking

Sentinel blocks websites at the operating system level by modifying the hosts file. The hosts file maps domain names to IP addresses before DNS resolution occurs.

### How it works

When blocking `facebook.com`, Sentinel adds this line to the hosts file:

```bash
127.0.0.1 facebook.com
127.0.0.1 www.facebook.com
```

This redirects any request to facebook.com to `127.0.0.1` (localhost), preventing access.

This approach has several advantages. It applies to all browsers (Chrome, Firefox, Safari, Edge, etc.). It applies to all applications, not just browsers. Additionally, it cannot be bypassed by switching browsers or using incognito mode. It also works after clearing the browser cache or cookies and during system restarts.

Limitations exist. Users with root access can manually edit the hosts file. VPNs or custom DNS servers could potentially override it, though this is uncommon. IP-based access still works, though most users don't know the IP addresses.

## Firewall layer

For stronger enforcement, Sentinel can add firewall rules to block traffic at the network level.

**Linux:** Uses `iptables`  
**macOS:** Uses `pf` (Packet Filter)  
**Windows:** Uses Windows Firewall

Enable firewall blocking:

```bash
sentinel block --websites reddit.com --duration 1h --firewall
```

Set as default:

```bash
sentinel config set firewall-enabled true
```

Or use ephemeral firewall blocking so it doesn't persist:

```bash
sentinel block --websites reddit.com --duration 1h --firewall=ephemeral
```

## Blocking modes

### Duration-based blocking

Block for a specific amount of time:

```bash
sentinel block --websites site.com --duration 2h30m
```

Supported units: `s` (seconds), `m` (minutes), `h` (hours), `d` (days), `w` (weeks)

### Time-based blocking

Block until a specific time:

```bash
sentinel block --websites site.com --until 17:00
```

### Indefinite blocking

Block without expiration:

```bash
sentinel block --websites site.com
```

Remains blocked until manually unblocked.

## Blocklists

Blocklists are curated collections of domains. Instead of blocking sites individually, blocklists provide comprehensive coverage.

### Community blocklists

Sentinel integrates with community-maintained blocklists:

- [**StevenBlack**](https://github.com/StevenBlack/hosts): Base list blocks ads, tracking, malware. Optional extensions for social media, gambling, fake news, and pornography
- [**oisd**](https://oisd.nl/): Big list blocks ads, tracking, phishing, malvertising, malware, spyware, ransomware, cryptojacking, and telemetry. NSFW list blocks pornography and adult content
- [**Energized Protection**](https://github.com/EnergizedProtection/block): Ads, tracking, spyware, malware. Extensions available for social media and pornography
- [**1Hosts**](https://github.com/badmojr/1Hosts): Ads, tracking, privacy threats. Separate addon list available for pornography
- [**Dan Pollock's Hosts**](https://someonewhocares.org/hosts/): Ads, tracking, spyware, malware, shock sites

View available blocklists:

```bash
sentinel blocklist registry
```

Add a blocklist:

```bash
sentinel blocklist add stevenblack-social
```

Block using it:

```bash
sentinel block --blocklists stevenblack-social --duration 2h
```

### Custom blocklists

Add any URL hosting a blocklist:

```bash
sentinel blocklist add my-custom-blocklist https://example.com/blocklist.txt
```

### Updating blocklists

Blocklists are cached locally and updated periodically:

```bash
# Update specific blocklist
sentinel blocklist update stevenblack-social

# Update all blocklists
sentinel blocklist update --all
```

Configure auto-update interval:

```bash
sentinel config set update-interval 7d
```

## Profiles

Profiles are saved blocking configurations that can be applied instantly.

Create a profile:

```bash
sentinel profile create work-mode --blocklists stevenblack-social --websites reddit.com,youtube.com
```

Apply it:

```bash
sentinel profile apply work-mode --duration 4h
```

View all profiles:

```bash
sentinel list profiles
```

Remove a profile:

```bash
sentinel profile remove work-mode
```

## Scheduling

Schedules automate blocking based on time.

### Create a schedule

```bash
sentinel schedule add --websites facebook.com,twitter.com --start 09:00 --end 17:00 --days mon,tue,wed,thu,fri --name "My work hours"
```

This blocks the specified websites Monday through Friday, 9 AM to 5 PM.

### Cron expressions

For more complex scheduling, use a [cron expression](https://en.wikipedia.org/wiki/Cron).

```bash
sentinel schedule add --websites reddit.com --cron "0 9-17 * * 1-5" --name "My work hours"
```

### Managing schedules

```bash
# List all schedules
sentinel list schedules

# Pause a schedule
sentinel schedule pause <id>

# Resume a schedule
sentinel schedule resume <id>

# Remove a schedule
sentinel schedule remove <id>
```

## Focus sessions

Focus sessions provide timed blocking and unblocking cycles.

### Pomodoro technique

```bash
sentinel pomodoro --websites youtube.com,twitter.com --duration 25m --rest 5m --cycles 4
```

This runs 4 cycles of 25-minute work blocks with 5-minute breaks.

## Protection mode

Lock the hosts file to prevent tampering:

```bash
sentinel lock
```

The hosts file cannot be modified, even with root access, until unlocked:

```bash
sentinel unlock
```

This is useful for parental controls (preventing children from unblocking sites) and self-control (adding friction to unblocking).

## The daemon

Sentinel runs a background daemon to handle scheduled blocks, timed unblocking, focus sessions, and automatic blocklist updates.

Start the daemon:

```bash
sentinel daemon
```

For most systems, running this as a system service is recommended. See [systemd service setup](/docs/advanced/systemd-service).
