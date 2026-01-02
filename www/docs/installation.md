# Installation

Sentinel supports Linux, macOS, and Windows. Choose your platform below.

## Linux & macOS

**Using install script:**

```bash
curl -fsSL https://sentinel.ju4n97.workers.dev/install | bash
```

**Manual Installation (Linux):**

```bash
# Download binary
wget https://github.com/ju4n97/sentinel/releases/latest/download/sentinel-linux-amd64

# Make executable
chmod +x sentinel-linux-amd64

# Move to system path
sudo mv sentinel-linux-amd64 /usr/local/bin/sentinel
```

**Manual Installation (macOS):**

```bash
# Download binary
curl -LO https://github.com/ju4n97/sentinel/releases/latest/download/sentinel-darwin-amd64

# Make executable
chmod +x sentinel-darwin-amd64

# Move to system path
sudo mv sentinel-darwin-amd64 /usr/local/bin/sentinel
```

## Windows

**Using install script:**

```ps1
powershell -c "irm sentinel.ju4n97.workers.dev/install.ps1 | iex"
```

**Manual installation:**

1. Download `sentinel-windows-amd64.exe` from [releases](https://github.com/ju4n97/sentinel/releases/latest)
2. Rename to `sentinel.exe`
3. Move to a directory in your PATH (e.g., `C:\Program Files\Sentinel\`)
4. Add that directory to your PATH environment variable

## Verify installation

```bash
sentinel version
```

You should see output like:

```bash
Sentinel v1.0.0
Platform: linux/amd64
Go version: go1.25.0
```

## Post-Installation setup

### Grant necessary permissions

Sentinel requires elevated privileges to modify system files. On first run:

**Linux/macOS:**

```bash
# Sentinel will prompt for sudo when needed
sentinel block -w example.com -d 1h
```

**Windows:**

```powershell
# Run PowerShell as Administrator
sentinel block -w example.com -d 1h
```

### Configure shell completion (optional)

**Bash:**

```bash
sentinel completion bash | sudo tee /etc/bash_completion.d/sentinel
```

**Zsh:**

```bash
sentinel completion zsh > ~/.zsh/completion/_sentinel
```

**Fish:**

```bash
sentinel completion fish > ~/.config/fish/completions/sentinel.fish
```

**PowerShell:**

```powershell
sentinel completion powershell | Out-File -FilePath $PROFILE
```

## Troubleshooting installation

### Permission denied errors

If you see "permission denied" errors, ensure you're running with elevated privileges:

```bash
sudo sentinel block -w example.com -d 1h
```

### Command not found

If `sentinel` isn't recognized:

1. Check if it's in your PATH: `which sentinel` (Linux/macOS) or `where sentinel` (Windows)
2. If not, add the installation directory to your PATH
3. Restart your terminal session
