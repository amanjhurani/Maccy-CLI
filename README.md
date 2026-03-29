# clipd — terminal clipboard manager for macOS

A fully-featured, keyboard-driven clipboard history manager that runs inside your existing terminal. Built with Go + Bubbletea.

## Features

- Auto-captures everything you copy via background clipboard watcher
- Smart type detection: `text`, `url`, `code`, `cmd`
- Fuzzy search across full history
- Tab filtering by type
- Pin / favourite entries
- Full content preview pane
- SQLite-backed history (`~/.config/clipd/history.db`)
- Export entire history to clipboard
- Runs inside your existing terminal — no new window, no Electron

## Requirements

- macOS (uses `pbpaste` / `pbcopy`)
- Go 1.22+  →  `brew install go`
- gcc (for sqlite3 CGO)  →  `xcode-select --install`

## Install

```bash
git clone git@github.com:amanjhurani/Maccy-CLI.git
cd clipd
sudo chown $(whoami) /usr/local/bin
make install
```

This builds the binary and copies it to `/usr/local/bin/clipd`.

## Usage

Just type in any terminal:

```bash
clipd
```

The TUI opens full-screen in your current terminal window. Your clipboard is watched automatically.

## Keybindings

| Key         | Action                        |
|-------------|-------------------------------|
| `↑` / `↓`  | Navigate entries              |
| `Enter`     | Copy selected to clipboard    |
| `p`         | Toggle pin / favourite        |
| `d`         | Delete selected entry         |
| `C`         | Clear history (keep pinned)   |
| `e`         | Export all history to clipboard |
| `Tab`       | Cycle through type tabs       |
| `Shift+Tab` | Cycle tabs backwards          |
| `Esc`       | Clear search                  |
| `q`         | Quit                          |

## Data

History is stored at:
```
~/.config/clipd/history.db
```

Max 500 entries. Oldest unpinned entries are pruned automatically.

## Uninstall

```bash
make uninstall
```
