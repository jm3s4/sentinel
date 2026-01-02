# Profiles

Profiles are saved blocking configurations that can be applied instantly. They store combinations of websites and blocklists for quick reuse.

## Creating profiles

Create a profile with websites:

```bash
sentinel profile create work-mode --websites reddit.com,youtube.com
```

Create a profile with blocklists:

```bash
sentinel profile create parental-control --blocklist stevenblack-gambling,stevenblack-porn
```

Combine websites and blocklists:

```bash
sentinel profile create deep-focus --blocklist stevenblack-social,oisd-big --websites youtube.com,twitter.com
```

## Applying profiles

Apply a profile for a specific duration:

```bash
sentinel profile apply work-mode --duration 4h
```

Apply until a specific time:

```bash
sentinel profile apply work-mode --until 17:00
```

Apply indefinitely:

```bash
sentinel profile apply work-mode
```

## Viewing profiles

List all profiles:

```bash
sentinel profile list
```

Show details of a specific profile:

```bash
sentinel profile show work-mode
```

Output:

```plain
profile: work-mode
Blocklists: stevenblack-social
Websites: reddit.com, youtube.com
```

## Modifying profiles

profiles are stored in the configuration file at:

- Linux/macOS: `~/.config/sentinel/profiles.toml`
- Windows: `%APPDATA%\sentinel\profiles.toml`

```bash
sentinel profile edit
```

This opens `~/.config/sentinel/profiles.toml` in your default editor.

profile format:

```toml
[profiles.work-mode]
blocklists = ["stevenblack-social"]
websites = ["reddit.com", "youtube.com"]

[profiles.parental-control]
blocklists = ["stevenblack-gambling", "stevenblack-porn"]
websites = []
```

## Removing profiles

Remove a profile:

```bash
sentinel profile remove work-mode
```
