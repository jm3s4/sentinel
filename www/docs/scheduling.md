# Scheduling

Schedules automate blocking based on time. They activate and deactivate blocks according to configured rules.

## Creating schedules

Schedule with specific days and time range:

```bash
sentinel schedule add \
  --websites facebook.com,twitter.com \
  --start 09:00 \
  --end 17:00 \
  --days mon,tue,wed,thu,fri \
  --name "Work hours"
```

Schedule with specific dates:

```bash
sentinel schedule add \
  --websites youtube.com \
  --start 08:00 \
  --end 18:00 \
  --dates 2025-01-15,2025-01-16 \
  --name "Exam days"
```

## Using cron expressions

For more complex scheduling:

```bash
sentinel schedule add \
  --websites reddit.com \
  --cron "0 9-17 * * 1-5" \
  --name "Weekday blocking"
```

Examples:

```bash
# Every weekday at 9 AM
--cron "0 9 * * 1-5"

# Every hour on the hour, Monday to Friday
--cron "0 * * * 1-5"

# Twice daily at 9 AM and 5 PM
--cron "0 9,17 * * *"

# Every 30 minutes during work hours
--cron "*/30 9-17 * * *"
```

## Combining websites and blocklists

```bash
sentinel schedule add \
  --blocklist stevenblack-social \
  --websites youtube.com,reddit.com \
  --start 09:00 \
  --end 17:00 \
  --days mon,tue,wed,thu,fri \
  --name "Work mode"
```

## Managing schedules

List all schedules:

```bash
sentinel list schedules
```

Output:

```plain
ID               Name              Status    Next activation
Nk3bZ9d7Hq2K     Work hours        Active    Tomorrow at 09:00
pX7vT4mQj6Lc     Exam week         Paused    2025-01-15 at 08:00
dL9cF1eRb3Zw     Weekend block     Active    Saturday at 00:00
```

View schedule details:

```bash
sentinel schedule show Nk3bZ9d7Hq2K
```

Output:

```plain
ID: Nk3bZ9d7Hq2K
Name: Work hours
Status: Active
Next activation: Tomorrow at 09:00
Websites: facebook.com, twitter.com
Blocklists: []
```

## Pausing and resuming

Pause a schedule:

```bash
sentinel schedule pause Nk3bZ9d7Hq2K
```

Pause all schedules:

```bash
sentinel schedule pause --all
```

Resume a paused schedule:

```bash
sentinel schedule resume Nk3bZ9d7Hq2K
```

Resume all schedules:

```bash
sentinel schedule resume --all
```

## Removing schedules

Remove a specific schedule:

```bash
sentinel schedule remove Nk3bZ9d7Hq2K
```

Remove multiple schedules:

```bash
sentinel schedule remove Nk3bZ9d7Hq2K,pX7vT4mQj6Lc,dL9cF1eRb3Zw
```

## Schedule storage

Schedules are stored in the configuration file:

* Linux/macOS: `~/.config/sentinel/schedules.toml`
* Windows: `%APPDATA%\sentinel\schedules.toml`

```toml
[[schedules]]
id = "Nk3bZ9d7Hq2K"
name = "Work hours"
websites = ["facebook.com", "twitter.com"]
blocklists = []
start = "09:00"
end = "17:00"
days = ["mon", "tue", "wed", "thu", "fri"]
enabled = true

[[schedules]]
id = "dL9cF1eRb3Zw"
name = "Weekend focus"
websites = ["reddit.com"]
blocklists = ["stevenblack-social"]
cron = "0 9-17 * * 6,0"
enabled = true
```

## Daemon requirement

Schedules require the Sentinel daemon to be running:

```bash
sentinel daemon
```

For persistent scheduling, run the daemon as a system service. See [systemd service setup](/docs/advanced/systemd-service).
