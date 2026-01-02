# Custom blocklists

Custom blocklists allow hosting and maintaining domain lists tailored to specific needs.

## Blocklist format

Blocklists use a simple text format with one domain per line:

```bash
facebook.com
twitter.com
instagram.com
reddit.com
```

Subdomains are supported:

```bash
www.facebook.com
m.facebook.com
api.facebook.com
```

## Comments and blank lines

Lines starting with `#` are treated as comments:

```bash
# Social media platforms
facebook.com
twitter.com
instagram.com

# News aggregators
reddit.com
news.ycombinator.com

# Video streaming
youtube.com
twitch.tv
```

Blank lines are ignored.

## Wildcard patterns

Some blocklist formats support wildcard patterns. Sentinel handles these patterns:

```bash
*.facebook.com
*.google-analytics.com
```

This blocks all subdomains of the specified domain.

## Hosts file format

Sentinel supports standard hosts file format:

```bash
127.0.0.1 facebook.com
127.0.0.1 twitter.com
0.0.0.0 instagram.com
```

The IP address (127.0.0.1 or 0.0.0.0) is ignored. Only the domain is extracted.

## Adding custom blocklists

Host the blocklist file on a web server accessible via HTTP or HTTPS:

```bash
sentinel blocklist add my-list https://example.com/blocklist.txt
```

The file must be publicly accessible without authentication.

## Local blocklists

For local files, use the file:// protocol:

```bash
sentinel blocklist add local-list file:///home/user/blocklists/custom.txt
```

This is useful for testing or maintaining private blocklists.

## Updating custom blocklists

Custom blocklists follow the same update schedule as community blocklists:

```bash
# Update specific blocklist
sentinel blocklist update my-list

# Update all blocklists
sentinel blocklist update --all
```

Configure update interval:

```bash
sentinel config set update-interval 7d
```

## Hosting blocklists

### GitHub

Host blocklists in a public GitHub repository:

```plain
https://raw.githubusercontent.com/username/repo/main/blocklist.txt
```

Add to Sentinel:

```bash
sentinel blocklist add my-github-list https://raw.githubusercontent.com/username/repo/main/blocklist.txt
```

### Personal web server

Host on any web server:

```plain
https://yourdomain.com/blocklists/custom.txt
```

Ensure the file has proper MIME type (text/plain) and CORS headers if serving cross-origin.

## Combining multiple sources

Create a master blocklist that combines multiple sources:

```bash
#!/bin/bash

# Download and combine multiple blocklists
curl -s https://source1.com/list.txt > combined.txt
curl -s https://source2.com/list.txt >> combined.txt
curl -s https://source3.com/list.txt >> combined.txt

# Remove duplicates
sort combined.txt | uniq > final.txt

# Upload to your server
scp final.txt user@server:/path/to/blocklists/
```

## Blocklist metadata

Store metadata in comments at the top of the file:

```bash
# Name: My Custom Blocklist
# Description: Curated list of distracting websites
# Maintainer: user@example.com
# Last Updated: 2025-01-02
# License: CC0-1.0

facebook.com
twitter.com
```

## Versioning

Use version control for blocklists:

```bash
# Version: 2.1.0
# Changelog:
#   2.1.0 - Added new streaming services
#   2.0.0 - Restructured categories
#   1.0.0 - Initial release

facebook.com
twitter.com
```

## Performance considerations

Large blocklists (10,000+ domains) may impact system performance. Have this in consideration when adding blocklists.

## Security considerations

Only add blocklists from trusted sources. Malicious blocklists could block legitimate services, redirect traffic to malicious servers
or contain tracking domains that log access patterns. Verify blocklist sources before adding them to Sentinel.
