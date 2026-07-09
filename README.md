# apichg

A TUI/CLI tool for managing API configurations across multiple AI Coding Agents.

## Supported Agents

| Agent | Config File | Key Format |
|-------|-------------|------------|
| Claude Code | `~/.claude/settings.json` | `ANTHROPIC_AUTH_TOKEN` / `ANTHROPIC_API_KEY` |
| OpenAI Codex | `~/.codex/config.toml` + `~/.codex/auth.json` | `OPENAI_API_KEY` |
| Gemini CLI | `~/.gemini/settings.json` | `apiKey` |
| OpenCode | `~/.config/opencode/opencode.json` | `provider.<name>.options.apiKey` |
| Hermes | `~/.hermes/config.yaml` | `api_key` |
| OpenClaw | `~/.openclaw/openclaw.json` | `api_key` |

## Installation

### Quick Install (Recommended)

**Windows (PowerShell):**

```powershell
powershell -c "irm https://raw.githubusercontent.com/ivenlau/apichg/main/install.ps1 | iex"
```

**macOS / Linux:**

```bash
curl -fsSL https://raw.githubusercontent.com/ivenlau/apichg/main/install.sh | bash
```

### Install from Source

Requires Go 1.22+.

```bash
git clone https://github.com/ivenlau/apichg.git
cd apichg
go build -o apichg .
```

**Windows:**

```powershell
git clone https://github.com/ivenlau/apichg.git
cd apichg
go build -o apichg.exe .
```

## Usage

### TUI Mode

Launch the interactive TUI by running without arguments:

```bash
./apichg
```

### CLI Mode

Use subcommands for specific operations:

```bash
# List providers
apichg provider list --app claude

# Show current provider
apichg provider current --app claude

# Switch provider
apichg provider switch <provider-id> --app claude

# Check environment
apichg env check
```

## Features

- **Multi-Agent Support**: Manage configurations for 6 different AI coding agents
- **Per-Agent Profiles**: Each agent has independent provider profiles
- **Import Config**: Import existing agent configurations with `i` key
- **Quick Switch**: Switch between providers with `s` key
- **Responsive UI**: Dashboard adapts to window size
- **Theme Colors**: Each agent has its own brand color

## Keyboard Shortcuts

### Home Page

| Key | Action |
|-----|--------|
| `Tab` | Cycle through agents |
| `Enter` | Open Provider Management |
| `s` | Quick switch provider |
| `q` | Quit |
| `?` | Toggle help |

### Provider List

| Key | Action |
|-----|--------|
| `↑↓` | Navigate |
| `Enter` | Switch to provider |
| `e` | Edit provider |
| `n` | New provider |
| `d` | Delete provider |
| `c` | Clone provider |
| `i` | Import config |
| `/` | Search |
| `Esc` | Back to Home |

### Provider Edit

| Key | Action |
|-----|--------|
| `Tab` | Next field |
| `Enter` | Save |
| `Esc` | Back |

## Architecture

```
apichg/
├── cmd/                    # CLI commands (Cobra)
├── internal/
│   ├── agent/              # Agent adapters
│   │   ├── base.go         # Adapter interface
│   │   ├── claude.go       # Claude Code adapter
│   │   ├── codex.go        # OpenAI Codex adapter
│   │   ├── gemini.go       # Gemini CLI adapter
│   │   ├── opencode.go     # OpenCode adapter
│   │   ├── hermes.go       # Hermes adapter
│   │   ├── openclaw.go     # OpenClaw adapter
│   │   └── registry.go     # Agent registry
│   ├── config/             # Config sync and backup
│   ├── detect/             # Agent detection
│   ├── env/                # Environment conflict detection
│   ├── store/              # SQLite data layer
│   │   ├── db.go           # Database initialization
│   │   ├── models.go       # Data models
│   │   ├── provider.go     # Provider CRUD
│   │   └── import.go       # Import logic
│   ├── tui/                # Bubble Tea TUI
│   │   ├── model.go        # Main TUI model
│   │   ├── styles.go       # Lipgloss styles
│   │   └── theme.go        # Color themes
│   └── update/             # Self-update mechanism
├── main.go                 # Entry point
├── go.mod                  # Go module definition
└── README.md               # This file
```

## Configuration

The database is stored at `~/.config/apichg/apichg.db`.

Each agent has independent profiles, so you can configure different API keys for different providers without conflicts.

## License

MIT
