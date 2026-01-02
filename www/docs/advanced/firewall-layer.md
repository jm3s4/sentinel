# Firewall layer

The firewall layer provides additional enforcement beyond hosts file modification. While hosts file blocking works for most cases, the firewall layer blocks traffic at the network level.

## How it works

Sentinel uses platform-specific firewall tools:

- **Linux**: iptables
- **macOS**: pf (Packet Filter)
- **Windows**: Windows Firewall with Advanced Security

When firewall blocking is enabled, Sentinel adds rules that drop all packets to blocked domains at the kernel level.

## Enabling firewall blocking

Enable for a single block command:

```bash
sentinel block --websites reddit.com --duration 1h --firewall
```

Set as default for all blocks:

```bash
sentinel config set firewall-enabled true
```

## Advantages over hosts file blocking

The firewall layer provides stronger enforcement:

- Blocks traffic even if applications bypass DNS resolution
- Prevents IP address-based access
- Works at the kernel level, before application layer
- Cannot be bypassed by modifying application DNS settings

## Platform-specific behavior

### Linux (iptables)

Sentinel adds rules to the OUTPUT chain:

```bash
iptables -A OUTPUT -d example.com -j DROP
```

These rules are removed automatically when unblocking.

### macOS (pf)

Sentinel modifies the pf configuration at `/etc/pf.conf`:

```plain
block drop out proto tcp to example.com
block drop out proto udp to example.com
```

Changes are loaded with:

```bash
pfctl -f /etc/pf.conf
```

### Windows

Sentinel creates outbound blocking rules in Windows Firewall:

```powershell
New-NetFirewallRule -DisplayName "Sentinel-Block-example.com" -Direction Outbound -Action Block -RemoteAddress example.com
```

## Verifying firewall rules

### Linux rules

```bash
sudo iptables -L OUTPUT -n -v
```

Look for rules with DROP target matching blocked domains.

### macOS rules

```bash
sudo pfctl -s rules
```

Look for block rules matching blocked domains.

### Windows rules

```powershell
Get-NetFirewallRule -DisplayName "Sentinel-*"
```

## Performance considerations

Firewall rules have minimal performance impact. Each blocked domain adds one rule to the firewall configuration. Systems can handle thousands of rules without noticeable slowdown. For blocking large numbers of domains (such as the ones in the blocklists), hosts file blocking is more efficient than firewall rules.

## Persistence

Firewall rules are managed by Sentinel and persist only while blocks are active. When unblocking or when timed blocks expire, Sentinel automatically removes the corresponding firewall rules.

## Troubleshooting

### Permission errors

Firewall modification requires root or administrator privileges:

**Linux/macOS:**

```bash
sudo sentinel block --websites example.com --firewall
```

**Windows:**
Run PowerShell as Administrator.

### Rules not being removed

If firewall rules persist after unblocking:

**Linux:**

```bash
sudo iptables -L OUTPUT -n --line-numbers
sudo iptables -D OUTPUT <line-number>
```

**macOS:**

```bash
sudo pfctl -f /etc/pf.conf
```

**Windows:**

```powershell
Get-NetFirewallRule -DisplayName "Sentinel-*" | Remove-NetFirewallRule
```
