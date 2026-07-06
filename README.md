# 🍅 TUI Pomodoro

A sleek, feature-rich, and customizable Pomodoro timer for your terminal built with **Go**, **Bubble Tea**, and **Lipgloss**.

![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-blue.svg)

---

## ✨ Features

- ⏱️ **Full Pomodoro Cycle**: Configurable Focus (Work), Short Break, and Long Break sessions.
- 🔄 **Cycle Tracker**: Visual cycle progress indicators (`Cycle 2/4  ● ● ○ ○`) and total completed sessions stats.
- 🕹️ **Manual Break & Focus Triggers**: Manually trigger a Short Break (`s`), Long Break (`l`), or Focus session (`w`) at any point without waiting for the current session to end.
- ⚙️ **Standardized Settings Menu**: Adjust durations, auto-start behavior, notifications, sound effects, and themes directly inside the TUI (`c`).
- 🎨 **Multiple Color Themes**: Built-in support for *Dracula*, *Nord*, *Tokyo Night*, *Gruvbox*, *Rosé Pine*, *Rosé Pine Moon*, *Rosé Pine Dawn*, and *Default Neon*.
- 🔔 **OS Notifications & Sound**: Desktop notifications (`notify-send` / `beeep`) and audio chime alerts when a session completes.
- ⏱️ **On-the-fly Time Adjustment**: Add (`+`) or subtract (`-`) minutes from the active timer in real time.
- 📟 **Big ASCII Clock**: Sharp, easily readable large ASCII digits for the remaining time.

---

## 🚀 Installation & Quick Start

### Prerequisites
- [Go](https://golang.org/doc/install) 1.20+ installed.

### Build from Source

```bash
# Clone the repository
git clone https://github.com/ikidon/tui-pomodoro.git
cd tui-pomodoro

# Run directly
go run main.go

# Or compile into a standalone binary
go build -o tui-pomodoro main.go
./tui-pomodoro
```

---

## ⌨️ Keyboard Shortcuts

| Key | Action |
|---|---|
| `Space` | Start / Pause / Resume timer |
| `s` | **Manual Short Break**: Immediately start a short break |
| `l` | **Manual Long Break**: Immediately start a long break |
| `w` | **Manual Focus**: Immediately start a focus session |
| `n` | **Skip**: Jump to the next session stage |
| `r` | **Reset**: Reset the current session timer |
| `+` / `=` | Add 1 minute to remaining time |
| `-` | Subtract 1 minute from remaining time |
| `c` | Open / Save **Settings Menu** |
| `q` / `Ctrl+C` | Quit application |

---

## ⚙️ Configuration File

Settings are saved automatically in TOML format at `~/.config/tui-pomodoro/config.toml`:

```toml
work_duration = 25
short_break_duration = 5
long_break_duration = 15
long_break_interval = 4
auto_start_break = false
auto_start_work = false
sound_enabled = true
notification_enabled = true
theme = "rose_pine"
```

### Configuration Options
- `work_duration`: Focus session length in minutes (default: `25`).
- `short_break_duration`: Short break length in minutes (default: `5`).
- `long_break_duration`: Long break length in minutes (default: `15`).
- `long_break_interval`: Work cycles completed before triggering a long break (default: `4`).
- `auto_start_break`: Automatically start break sessions when focus ends (default: `false`).
- `auto_start_work`: Automatically start focus session when break ends (default: `false`).
- `sound_enabled`: Enable audio chime alerts (default: `true`).
- `notification_enabled`: Enable OS desktop notifications (default: `true`).
- `theme`: Active color theme (`rose_pine`, `rose_pine_moon`, `rose_pine_dawn`, `dracula`, `nord`, `tokyo_night`, `gruvbox`, `default`).

---

## 🎨 Themes Showcase

You can switch themes seamlessly inside the TUI settings menu (`c`):
- **Rosé Pine**: All-natural palette with soft pinks, cyans, and deep muted purple background
- **Rosé Pine Moon**: Muted dark variant of Rosé Pine
- **Rosé Pine Dawn**: Elegant light theme variant of Rosé Pine
- **Dracula**: Purple accents with dark background
- **Nord**: Arctic ice blue palette
- **Tokyo Night**: Vibrant neon blues and pinks
- **Gruvbox**: Warm retro orange and yellow tones
- **Default Neon**: High-contrast bright cyan and violet

---

## 📄 License

Distributed under the MIT License.
