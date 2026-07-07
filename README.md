# proctree

Interactive process tree viewer and manager for Linux/macOS.

![CI](https://github.com/YOUR_USERNAME/proctree/workflows/CI/badge.svg)
[![Go Report Card](https://goreportcard.com/badge/github.com/YOUR_USERNAME/proctree)](https://goreportcard.com/report/github.com/YOUR_USERNAME/proctree)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## Features

- Real-time process monitoring with memory and CPU usage
- Process grouping by application name
- Category filtering (System, Docker, Browsers, Dev, Other)
- Interactive dashboard with system overview
- Process management (kill, memory limits)
- Memory growth alerts (>20% increase highlighted)
- Vim-style keyboard navigation

## Installation

### Homebrew (macOS/Linux)

```bash
brew tap YOUR_USERNAME/proctree
brew install proctree
```

### From Source

```bash
go install github.com/YOUR_USERNAME/proctree/cmd/proctree@latest
```

### Download Binary

Download the latest release from the [releases page](https://github.com/YOUR_USERNAME/proctree/releases).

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
# Build
make build

# Run tests
make test

# Run linter
make lint

# Install locally
make install
```

## Requirements

- Go 1.23+
- Linux or macOS
- Root privileges for process management features

## License

MIT License - see [LICENSE](LICENSE) for details.
