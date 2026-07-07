# proctree

Interactive TUI process manager with memory tracking and category filtering.

## Features

- Real-time process monitoring with memory and CPU usage
- Process grouping by application name
- Category filtering (System, Docker, Browsers, Dev, Other)
- Interactive dashboard with system overview
- Process management (kill, memory limits)
- Memory growth alerts (>20% increase highlighted)
- Vim-style keyboard navigation

## Installation

### From Source

```bash
go install github.com/YOUR_USERNAME/proctree/cmd/proctree@latest
```

### Download Binary

Download from [Releases](../../releases).

## Usage

```bash
# Run with root privileges (required for process management)
sudo proctree
```

### Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `Tab` / `h` / `l` | Switch category tabs |
| `1-7` | Jump to specific category |
| `↑` / `k` | Move cursor up |
| `↓` / `j` | Move cursor down |
| `Enter` / `Space` | Expand/collapse process group |
| `e` | Expand all groups |
| `c` | Collapse all groups |
| `i` | Show process info |
| `r` | Manual refresh |
| `a` | Toggle auto-refresh |
| `d` | Kill process (SIGTERM) |
| `D` | Force kill (SIGKILL) |
| `L` | Set memory limit |
| `q` | Quit |

### Categories

- **Dashboard**: System overview with CPU, RAM, and top processes
- **All**: All processes
- **System**: System services (systemd, dbus, etc.)
- **Docker**: Container-related processes
- **Browsers**: Web browsers and Electron apps
- **Dev**: Development tools (node, python, go, etc.)
- **Other**: Uncategorized processes

## Building

```bash
make build    # Build binary
make test     # Run tests
make lint     # Run go vet
make install  # Install to /usr/local/bin
```

## Requirements

- Go 1.23+
- Linux or macOS
- Root privileges for process management

## License

MIT
