# MineWorker

[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A terminal-based Minecraft server management tool built with Go and [Bubble Tea](https://github.com/charmbracelet/bubbletea).

```
 ███╗   ███╗██╗███╗   ██╗███████╗██╗    ██╗ ██████╗ ██████╗ ██╗  ██╗███████╗██████╗ 
 ████╗ ████║██║████╗  ██║██╔════╝██║    ██║██╔═══██╗██╔══██╗██║ ██╔╝██╔════╝██╔══██╗
 ██╔████╔██║██║██╔██╗ ██║█████╗  ██║ █╗ ██║██║   ██║██████╔╝█████╔╝ █████╗  ██████╔╝
 ██║╚██╔╝██║██║██║╚██╗██║██╔══╝  ██║███╗██║██║   ██║██╔══██╗██╔═██╗ ██╔══╝  ██╔══██╗
 ██║ ╚═╝ ██║██║██║ ╚████║███████╗╚███╔███╔╝╚██████╔╝██║  ██║██║  ██╗███████╗██║  ██║
 ╚═╝     ╚═╝╚═╝╚═╝  ╚═══╝╚══════╝ ╚══╝╚══╝  ╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝
```

## Features

- 🌍 **World Management** — Create, configure, and manage multiple Minecraft server worlds
- ⚙️ **Server Support** — Vanilla, Paper, Fabric, Forge, NeoForge, and Quilt
- ☕ **Java Management** — Automatic Java version detection and installation per world
- 📦 **Mod Management** — Install and update mods for modded servers
- 💾 **Backup & Sync** — Local backups with optional cloud storage (Google Drive, Dropbox)
- 🖥️ **Session Management** — Run servers in tmux/screen sessions
- 🎨 **Beautiful TUI** — Full-screen terminal interface powered by Bubble Tea

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/neuronexul/mineworker-go.git
cd mineworker-go

# Build
go build -o mcworker ./cmd/cli

# Run
./mcworker
```

### Requirements

- Go 1.25 or later
- Linux, macOS, or Windows
- tmux or screen (optional, for background server sessions)

## Usage

Simply run the `mcworker` command to launch the interactive TUI:

```bash
mcworker
```

All functionality is driven through the TUI with proper interactive elements — no subcommands required.

### Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `↑` / `k` | Navigate up |
| `↓` / `j` | Navigate down |
| `1-4` | Quick select menu item |
| `Enter` | Confirm selection |
| `q` | Quit |

## World Configuration

Each world is a self-contained unit with its own `worker.json` configuration:

```json
{
  "world": {
    "name": "survival-01",
    "minecraft_version": "1.20.4"
  },
  "server": {
    "type": "paper",
    "jar": "paper-1.20.4.jar",
    "eula_accepted": true
  },
  "java": {
    "version": "17",
    "vendor": "temurin"
  },
  "resources": {
    "ram": { "min": "2G", "max": "6G" }
  }
}
```

## Architecture

```
┌──────────────────────────────┐
│        Bubble Tea TUI        │  ← menus, forms, dashboards
└──────────────▲───────────────┘
               │
┌──────────────┴───────────────┐
│      Domain / Core Logic     │  ← worlds, servers, mods
└──────────────▲───────────────┘
               │
┌──────────────┴───────────────┐
│     System / Integrations    │  ← Java, tmux, cloud, fs
└──────────────────────────────┘
```

## Project Structure

```
mineworker-go/
├── cmd/cli/              # Entry point
├── internal/
│   ├── tui/              # Bubble Tea models
│   ├── domain/           # Pure business logic
│   ├── servers/          # Server type implementations
│   ├── runtime/          # Java, sessions, processes
│   └── storage/          # Backup providers
└── configs/              # Default templates
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — Style definitions
- [Charm](https://charm.sh/) — For the amazing terminal tools ecosystem
