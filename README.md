# mvg-tui

A terminal UI for real-time Munich (MVG) public transit departures and connections.

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lipgloss](https://github.com/charmbracelet/lipgloss), and [Cobra](https://github.com/spf13/cobra).

## Features

- **Connection search** — find routes between two stations with transfers, delays, and platform info
- **Departure board** — real-time departures from any station
- **First-run wizard** — guided setup for home and office stations
- **Auto-refresh** — updates every 30 seconds
- **MVG brand colors** — color-coded transport labels (U-Bahn, S-Bahn, Tram, Bus)
- **Responsive layout** — adapts to terminal width
- **TOML config** — stored at `~/.config/mvg-tui/config.toml`

## Install

```bash
go install github.com/nikhileshva/mvg-tui@latest
```

Or build from source:

```bash
git clone https://github.com/nikhileshva/mvg-tui.git
cd mvg-tui
go build -o mvg-tui .
```

## Usage

```bash
# Launch with configured home → office connections
mvg-tui

# Connections between two stations
mvg-tui --from "Marienplatz" --to "Garching-Forschungszentrum"

# Departure board for a single station
mvg-tui --from "Hauptbahnhof"

# Show resolved configuration
mvg-tui config

# Enable debug logging
mvg-tui --debug
```

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `h` | Home → Office connections |
| `o` | Office → Home connections |
| `s` / `/` | Search for a station |
| `r` | Refresh |
| `↑` / `k` | Move up |
| `↓` / `j` | Move down |
| `Enter` | Expand / collapse route details |
| `Esc` | Back |
| `q` / `Ctrl+C` | Quit |

## Configuration

On first run, the wizard guides you through picking home and office stations. The config file is saved to `~/.config/mvg-tui/config.toml`:

```toml
version = 1

[stations]
home = "Marienplatz"
office = "Garching-Forschungszentrum"

[settings]
refresh_interval = "30s"
show_platform = true
```

## Dependencies

- [go-mvg](https://github.com/nikhileshva/go-mvg) — Go client library for the MVG API

## License

MIT
