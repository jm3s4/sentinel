# systemd service

Running Sentinel as a systemd service ensures the daemon starts automatically on boot and restarts if it crashes.

## Creating the service file

Create `/etc/systemd/system/sentinel`:

```ini
[Unit]
Description=Sentinel daemon
After=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/sentinel daemon
Restart=on-failure
RestartSec=5
User=root
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

## Installing the service

Reload systemd configuration:

```bash
sudo systemctl daemon-reload
```

Enable the service to start on boot:

```bash
sudo systemctl enable sentinel
```

Start the service:

```bash
sudo systemctl start sentinel
```

## Managing the service

Check service status:

```bash
sudo systemctl status sentinel
```

View logs:

```bash
sudo journalctl -u sentinel -f
```

Stop the service:

```bash
sudo systemctl stop sentinel
```

Restart the service:

```bash
sudo systemctl restart sentinel
```

Disable automatic startup:

```bash
sudo systemctl disable sentinel
```

## Service configuration options

### Running as non-root user

By default, the service runs as root because Sentinel requires elevated privileges to modify system files. If your setup allows, you can run as a specific user:

```ini
[Service]
User=sentinel
Group=sentinel
```

The user must have sudo privileges for hosts file modification.

### Custom configuration directory

Specify a custom configuration directory:

```ini
[Service]
Environment="SENTINEL_CONFIG_DIR=/etc/sentinel"
ExecStart=/usr/local/bin/sentinel daemon
```

### Resource limits

Limit CPU and memory usage:

```ini
[Service]
CPUQuota=50%
MemoryLimit=256M
ExecStart=/usr/local/bin/sentinel daemon
```

## Automatic restart on failure

The service is configured to restart automatically if it crashes:

```ini
[Service]
Restart=on-failure
RestartSec=5
```

This ensures schedules and timed blocks continue to function even after unexpected failures.

## Log rotation

systemd automatically manages log rotation through journald. Configure retention:

```bash
# Keep logs for 1 month
sudo journalctl --vacuum-time=1month

# Limit log size to 100MB
sudo journalctl --vacuum-size=100M
```

## Uninstalling the service

Stop and disable the service:

```bash
sudo systemctl stop sentinel
sudo systemctl disable sentinel
```

Remove the service file:

```bash
sudo rm /etc/systemd/system/sentinel
sudo systemctl daemon-reload
```

## Alternative: user service

If you want to run Sentinel as a user service instead of system service.

Create `~/.config/systemd/user/sentinel`:

```ini
[Unit]
Description=Sentinel website blocker daemon
After=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/sentinel daemon
Restart=on-failure
RestartSec=5

[Install]
WantedBy=default.target
```

Enable and start:

```bash
systemctl --user enable sentinel
systemctl --user start sentinel
```

Manage with user commands:

```bash
systemctl --user status sentinel
systemctl --user stop sentinel
systemctl --user restart sentinel
```

## macOS alternative (launchd)

For macOS, use launchd instead of systemd.

Create `~/Library/LaunchAgents/com.sentinel.daemon.plist`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.sentinel.daemon</string>
    <key>ProgramArguments</key>
    <array>
        <string>/usr/local/bin/sentinel</string>
        <string>daemon</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>StandardOutPath</key>
    <string>/tmp/sentinel.log</string>
    <key>StandardErrorPath</key>
    <string>/tmp/sentinel.error.log</string>
</dict>
</plist>
```

Load the service:

```bash
launchctl load ~/Library/LaunchAgents/com.sentinel.daemon.plist
```

Unload:

```bash
launchctl unload ~/Library/LaunchAgents/com.sentinel.daemon.plist
```

## Windows alternative (Task Scheduler)

For Windows, use Task Scheduler.

Create a scheduled task:

```powershell
$action = New-ScheduledTaskAction -Execute "C:\Program Files\Sentinel\sentinel.exe" -Argument "daemon"
$trigger = New-ScheduledTaskTrigger -AtStartup
$principal = New-ScheduledTaskPrincipal -UserId "SYSTEM" -LogonType ServiceAccount -RunLevel Highest
$settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1)

Register-ScheduledTask -TaskName "Sentinel Daemon" -Action $action -Trigger $trigger -Principal $principal -Settings $settings
```

Start the task:

```powershell
Start-ScheduledTask -TaskName "Sentinel Daemon"
```

Stop the task:

```powershell
Stop-ScheduledTask -TaskName "Sentinel Daemon"
```

Remove the task:

```powershell
Unregister-ScheduledTask -TaskName "Sentinel Daemon" -Confirm:$false
```
