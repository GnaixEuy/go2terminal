<div align="center">

<img src="docs/images/logo.svg" width="112" alt="go2terminal logo">

# go2terminal

**Open a terminal in the current folder with one click.** A tiny cross-platform tool for macOS, Windows and Linux — a single binary with no runtime dependencies.

[![CI](https://github.com/GnaixEuy/go2terminal/actions/workflows/ci.yml/badge.svg)](https://github.com/GnaixEuy/go2terminal/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/GnaixEuy/go2terminal?include_prereleases&sort=semver)](https://github.com/GnaixEuy/go2terminal/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/GnaixEuy/go2terminal)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Linux-lightgrey)

[简体中文](README.md) | English

<img src="docs/images/demo-macos.svg" width="820" alt="macOS: click the go2terminal button in the Finder toolbar to open a terminal in that folder">

</div>

## Contents

- [Features](#features)
- [Installation](#installation)
- [Getting started](#getting-started)
- [Command-line usage](#command-line-usage)
- [Supported terminals](#supported-terminals)
- [How it works](#how-it-works)
- [FAQ](#faq)
- [Uninstall](#uninstall)
- [Development](#development)
- [License](#license)

## Features

- **One click**: a Finder toolbar button on macOS, a context-menu entry on Windows — the terminal opens right in that folder.
- **Picks a terminal for you**: prefers the better terminal you have installed (iTerm2, Windows Terminal, …) and falls back to the system one.
- **Or choose your own**: `-t Warp`, `-t kitty`, or the `GO2TERMINAL_APP` environment variable; you can also pin it at install time.
- **CLI friendly**: pass a folder or a file (its parent folder is used); `-n` prints the command instead of running it.
- **Clean install**: macOS only creates `~/Applications/go2terminal.app`; Windows only writes to the current user's registry, no admin rights needed. `uninstall` reverts it.
- **Visible errors**: when launched from the GUI there is no console, so errors also show up as a system notification.

## Installation

### Pre-built binaries

Download the file for your platform from [Releases](https://github.com/GnaixEuy/go2terminal/releases):

| OS | File |
| --- | --- |
| macOS (Apple silicon) | `go2terminal-darwin-arm64` |
| macOS (Intel) | `go2terminal-darwin-amd64` |
| Windows | `go2terminal-windows-amd64.exe` / `go2terminal-windows-arm64.exe` |
| Linux | `go2terminal-linux-amd64` / `go2terminal-linux-arm64` |

Rename it to `go2terminal` (`go2terminal.exe` on Windows) and keep it somewhere permanent. On macOS / Linux make it executable:

```bash
chmod +x go2terminal
```

> [!NOTE]
> The macOS binaries are not notarized, so Gatekeeper blocks them on first run. Once you trust the file, run:
>
> ```bash
> xattr -d com.apple.quarantine ./go2terminal
> ```

### With Go

Requires Go 1.21+:

```bash
go install github.com/GnaixEuy/go2terminal@latest
```

### From source

```bash
git clone https://github.com/GnaixEuy/go2terminal.git
```

```bash
cd go2terminal && go build -o go2terminal .
```

## Getting started

### macOS: Finder toolbar button

1. Install it. This creates `~/Applications/go2terminal.app`:

   ```bash
   ./go2terminal install
   ```

   To default to another terminal (for example Warp), add `-t`:

   ```bash
   ./go2terminal install -t Warp
   ```

2. In Finder open `~/Applications`, then **hold ⌘** and drag `go2terminal.app` onto the toolbar of the Finder window.
3. Click the button in any Finder window to open a terminal in that folder. The first time, macOS asks for permission to control Finder — click OK.

### Windows: context menu

<p align="center">
  <img src="docs/images/demo-windows.svg" width="820" alt="Windows: right-click in Explorer and choose the go2terminal entry">
</p>

1. Put `go2terminal.exe` somewhere permanent (for example `%LOCALAPPDATA%\Programs\go2terminal\`) and run:

   ```powershell
   .\go2terminal.exe install
   ```

   To pin a terminal, for example PowerShell 7: `.\go2terminal.exe install -t pwsh.exe`

2. Right-click a folder or the empty area inside one and choose **在此处打开终端 (go2terminal)** ("Open terminal here"). On Windows 11 it is under **Show more options**.

Without installing: add the program's folder to `PATH`, then type `go2terminal` in Explorer's address bar and press Enter.

### Linux

Most file managers already have "Open in Terminal", so go2terminal is mainly a CLI tool here: put it on your `PATH` and run `go2terminal` anywhere, or call `go2terminal %f` from a file-manager custom action (Thunar custom actions, Nautilus scripts, …).

## Command-line usage

<p align="center">
  <img src="docs/images/cli.svg" width="720" alt="Command-line examples">
</p>

```text
go2terminal [options] [folder-or-file]
go2terminal install [-t terminal]
go2terminal uninstall
```

| Option | Description |
| --- | --- |
| `-t <terminal>` | Terminal to use. An app name on macOS (e.g. `Warp`), an executable name or full path on Windows / Linux |
| `-n` | Print the command that would run, without opening anything |
| `-notify` | Also send a system notification on success |
| `-finder` | macOS only: use the folder of the frontmost Finder window |
| `-v` | Print the version |
| `-h` | Show help |

| Environment variable | Description |
| --- | --- |
| `GO2TERMINAL_APP` | Default terminal, same as `-t`; the flag wins |
| `TERMINAL` | Linux / BSD only: tried first when no terminal is given |

Examples:

```bash
go2terminal                      # default terminal in the current folder
go2terminal ~/Downloads          # a specific folder
go2terminal ./main.go            # a file: opens its parent folder
go2terminal -t kitty .           # use kitty
go2terminal -n                   # only show what would run
```

> Help text and messages are currently in Chinese.

## Supported terminals

Without `-t`, the first available terminal in this order is used:

| OS | Auto-detection order | With `-t` |
| --- | --- | --- |
| macOS | iTerm2 → Terminal | Any terminal app that can open a folder, e.g. `Warp` |
| Windows | Windows Terminal → PowerShell 7 → Windows PowerShell → cmd | `wt.exe`, `pwsh.exe`, `cmd.exe`, or a full path to any terminal |
| Linux / BSD | `$TERMINAL` → x-terminal-emulator → gnome-terminal → konsole → xfce4-terminal → kitty → alacritty → wezterm → foot → tilix → terminator → xterm | Any of these, or another terminal that honors the working directory |

## How it works

```mermaid
flowchart TD
    A[Start go2terminal] --> B{Folder given on the command line?}
    B -- yes --> P[Use it<br/>parent folder if it is a file]
    B -- no --> C{macOS and launched as .app<br/>or -finder given?}
    C -- no --> W[Use the working directory]
    C -- yes --> D{Frontmost Finder<br/>folder readable?}
    D -- yes --> F[Use the Finder folder]
    D -- no --> H[Use the home folder]
    P --> T[Pick terminal: -t → GO2TERMINAL_APP → auto-detect]
    W --> T
    F --> T
    H --> T
    T --> O[Open the terminal there]
```

- **macOS**: runs `open -a <terminal> <folder>`. The Finder folder is read with AppleScript, which needs the Automation › Finder permission.
- **Windows**: Windows Terminal gets `wt -d <folder>`; PowerShell / cmd start in a new console with that folder as working directory.
- **Linux**: passes each known terminal its own folder flag (such as `--working-directory`) and also sets the working directory, which covers other terminals.

## FAQ

<details>
<summary><b>macOS says the app "cannot be opened because the developer cannot be verified"</b></summary>

The pre-built binaries are not notarized. After checking where the file came from, run `xattr -d com.apple.quarantine ./go2terminal`, or right-click it in Finder and choose Open. Builds from `go install` or source are not affected.
</details>

<details>
<summary><b>macOS: the toolbar button opens my home folder instead of the current one</b></summary>

go2terminal could not read the Finder folder. Usually:

- Permission is missing: check System Settings › Privacy & Security › Automation and make sure Finder is enabled under go2terminal.
- The window shows a virtual location (Recents, AirDrop, search results) that has no real folder.
</details>

<details>
<summary><b>macOS: GO2TERMINAL_APP is set but the toolbar button ignores it</b></summary>

Apps started from Finder do not see variables from shell profiles such as `~/.zshrc`. Reinstall with `go2terminal install -t <terminal>` to store the terminal in the app itself.
</details>

<details>
<summary><b>Windows 11: the menu entry is missing</b></summary>

Windows 11 shows a compact menu by default; go2terminal is under **Show more options** (or Shift + right-click). If you moved `go2terminal.exe`, run `install` again.
</details>

<details>
<summary><b>Windows: -h or -n prints nothing</b></summary>

The Windows release is built as a GUI program so no console window flashes when it is started from the context menu; the downside is no console output. For CLI output, use a build from `go install` or source.
</details>

<details>
<summary><b>Linux: "no usable terminal found"</b></summary>

Your terminal is not in the auto-detection list. Use `-t`, or set `TERMINAL` / `GO2TERMINAL_APP`, e.g. `export TERMINAL=ghostty`.
</details>

## Uninstall

```bash
go2terminal uninstall
```

- macOS: removes `~/Applications/go2terminal.app` (only if go2terminal created it). Hold ⌘ and drag the toolbar button away yourself.
- Windows: removes the context-menu entries.
- Then delete the go2terminal binary.

## Development

```bash
go test ./...
```

```bash
go build -ldflags "-X main.version=dev" -o go2terminal .
```

- Platform code is split by file suffix: `terminal_darwin.go`, `terminal_windows.go`, `terminal_unix.go`. Platform-independent argument rules live in `terminals.go` so they can be tested on any OS.
- Pushing a `v*` tag runs the [release workflow](.github/workflows/release.yml), which builds all binaries and publishes a GitHub Release.

Issues and pull requests are welcome. When adding a terminal, add its argument rule in `terminals.go` and a test in `main_test.go`.

## License

Released under the [MIT License](LICENSE).
