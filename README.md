# nanoy

**nanoy** is a multi-window terminal text editor written in **100% pure Go** (`CGO_ENABLED=0`, zero external dependencies).  `nanoy` combines familiar **Windows Notepad** editing shortcuts and text selection with a **Borland C++ / Turbo Vision 2.0** style windowing environment inspired by [`screeny`](https://github.com/dlevinson5/screeny).

You can open, tile, cascade, move, resize, and edit multiple files simultaneously, with mouse support, built-in syntax highlighting, and a live color configuration dialog backed by `~/.nanoy`.

![img.png](img.png)

## Features

- **Pure Go, zero dependencies**: Compiles to a single static binary (`CGO_ENABLED=0`) for Linux, Raspberry Pi, and macOS.
- **Multi-file Borland C / Turbo Vision UI (Classic Mode by default)**:
  - Authentic dark-blue/silver Turbo Vision interface enabled by default (toggleable to the sleek dark grey Dark Mode via **Options → Dark mode** or `D` in `F12`).
  - Top dropdown menu bar (`File`, `Edit`, `Window`, `Options`, `Help`), desktop stipple, 256-color drop shadows, bottom open-file tab strip, and clickable function-key bar.
  - Overlapping, movable, resizable, zoomable (`F11`), tiled (`F9`), and cascaded editor windows.
  - Full SGR mouse support: click & drag to select text, drag title bars to move, drag edges or `└─`/`─┘` grips to resize, `[■]` close / `[↑]` zoom buttons, scroll wheel, clickable tabs and menus.
- **Windows Notepad-style editing & text selection**:
  - Multi-step `Ctrl-Z` Undo and `Ctrl-Y` (`Ctrl-Shift-Z`) Redo, `Ctrl-X` Cut, `Ctrl-C` Copy, `Ctrl-V` Paste (shared across open windows), `Del` Delete, `Ctrl-A` Select all, and **Edit → Time/Date**.
  - Full keyboard & mouse text selection (`Shift` + arrows/`Home`/`End`/`PgUp`/`PgDn`, `Ctrl-Shift` + `Left`/`Right`/`Home`/`End`, and mouse click-and-drag).
  - **Find** (`Ctrl-F`, `Ctrl-N` / `Alt-W` Find next, `Shift-F8` / `Alt-P` Find previous) and **Replace** (`Ctrl-H`, with Match case, Replace, and Replace All) dialogs, plus `Ctrl-G` Go To line and `Ctrl-S` Save / `Ctrl-O` Save as... / `Ctrl-W` Close window.
- **External change detection**: If a file you are editing is modified on disk by another program, `nanoy` shows a **File Changed** dialog asking whether to **Reload** it from disk (discarding your local changes) or **Keep** your version.
- **Built-in Syntax Highlighting**:
  - Supports **Python** (`.py`, `.pyw`, `.pyi`), **Bash** (`.sh`, `.bash`, `.zsh`, `.bashrc`, `.zshrc`, plus `#!` shebangs), **C / C++** (`.c`, `.h`, `.cpp`, `.cc`, `.cxx`, `.hpp`, `.hh`, `.hxx`), **Go** (`.go`), **Rust** (`.rs`), **TypeScript** (`.ts`, `.tsx`, `.mts`, `.cts`), and **JavaScript** (`.js`, `.jsx`, `.mjs`, `.cjs`).
- **Bundled Base Config + `~/.nanoy` Overrides + Live Color Dialog (`F12`)**:
  - Default token colors and extension mappings live in the bundled `src/base_config.json` embedded into the binary.
  - Customize colors globally or per file extension (including adding custom extensions) via **Options → Syntax colors... (`F12`)**, with a live syntax-highlighted code preview. Changes are saved to `~/.nanoy` and merged over the bundled defaults on startup.

**About/build information:** The Help → About dialog shows the application version and build number. Build numbering starts at `1000` and increases by one for each subsequent GitHub change set.

## Installation

### Quick Install (`curl` for Linux and OS X / macOS)

Run the installer script to detect your OS (`linux` or `darwin`) and CPU architecture (`amd64`, `arm64`, `armv7l`, `armv6l`), verify the SHA-256 checksum, and install `nanoy` into `/usr/local/bin` (or `~/.local/bin` if unprivileged):

```sh
curl -fsSL https://raw.githubusercontent.com/dlevinson5/nanoy/main/nanoy.sh | sh
```

Useful installer options:

```sh
# Install into ~/.local/bin without sudo
curl -fsSL https://raw.githubusercontent.com/dlevinson5/nanoy/main/nanoy.sh | sh -s -- --prefix ~/.local/bin

# Build from source tarball using your local Go toolchain
curl -fsSL https://raw.githubusercontent.com/dlevinson5/nanoy/main/nanoy.sh | sh -s -- --source

# Install a specific release tag
curl -fsSL https://raw.githubusercontent.com/dlevinson5/nanoy/main/nanoy.sh | sh -s -- --version v1.0.0
```

> If `nanoy` is installed to `~/.local/bin` and that directory is not on your `PATH`, add `export PATH="$HOME/.local/bin:$PATH"` to your shell profile (`~/.bashrc`, `~/.zshrc`, or `~/.profile`).

---

### Installing on Linux

#### Option 1: Prebuilt Binary (x86_64, ARM64, Raspberry Pi)

Check your architecture with `uname -m` (`x86_64` → `amd64`, `aarch64` → `arm64`, `armv7l` → `armv7`, `armv6l` → `armv6`), then download and install from [GitHub Releases](https://github.com/dlevinson5/nanoy/releases/latest):

```sh
# Example for 64-bit x86 Linux (replace linux_amd64 with linux_arm64, linux_armv7, or linux_armv6 as needed)
ARCH=linux_amd64
curl -fsSLO "https://github.com/dlevinson5/nanoy/releases/latest/download/nanoy_${ARCH}.tar.gz"
curl -fsSLO "https://github.com/dlevinson5/nanoy/releases/latest/download/checksums.txt"
grep "nanoy_${ARCH}.tar.gz" checksums.txt | sha256sum -c -

tar -xzf "nanoy_${ARCH}.tar.gz"
sudo install -m 0755 nanoy /usr/local/bin/nanoy
```

To install for your user only without `sudo`:

```sh
mkdir -p ~/.local/bin
install -m 0755 nanoy ~/.local/bin/nanoy
```

#### Option 2: Build from Source on Linux

Requires **Go 1.21+**, `git`, and `make` (no C compiler or external Go modules needed):

```sh
# Install prerequisites (example for Debian/Ubuntu/Raspberry Pi OS)
sudo apt update && sudo apt install -y golang git make

git clone https://github.com/dlevinson5/nanoy.git
cd nanoy
make build
sudo make install   # installs to /usr/local/bin/nanoy
```

*(On Fedora/RHEL use `sudo dnf install golang git make`; on Arch use `sudo pacman -S go git make`. If your distro packages an older Go version, install Go 1.21+ from [go.dev/dl](https://go.dev/dl/).)*

---

### Installing on OS X / macOS

#### Option 1: Prebuilt Binary (Apple Silicon & Intel)

Download the archive for your Mac (`darwin_arm64` for Apple Silicon M1–M4, or `darwin_amd64` for Intel) from [GitHub Releases](https://github.com/dlevinson5/nanoy/releases/latest):

```sh
# Apple Silicon (M1 / M2 / M3 / M4) — use darwin_amd64 for Intel Macs
ARCH=darwin_arm64
curl -fsSLO "https://github.com/dlevinson5/nanoy/releases/latest/download/nanoy_${ARCH}.tar.gz"
curl -fsSLO "https://github.com/dlevinson5/nanoy/releases/latest/download/checksums.txt"
grep "nanoy_${ARCH}.tar.gz" checksums.txt | shasum -a 256 -c -

tar -xzf "nanoy_${ARCH}.tar.gz"
sudo mkdir -p /usr/local/bin
sudo install -m 0755 nanoy /usr/local/bin/nanoy
```

To install without `sudo`:

```sh
mkdir -p ~/.local/bin
install -m 0755 nanoy ~/.local/bin/nanoy
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
```

> **Note:** If you downloaded the archive through a web browser instead of `curl` and macOS Gatekeeper blocks execution, clear the quarantine attribute with:
> `xattr -d com.apple.quarantine /usr/local/bin/nanoy`

#### Option 2: Build from Source on OS X / macOS

Requires **Go 1.21+** (via [Homebrew](https://brew.sh/) or [go.dev/dl](https://go.dev/dl/)) and Xcode Command Line Tools (`git`, `make`):

```sh
brew install go
git clone https://github.com/dlevinson5/nanoy.git
cd nanoy
make build
sudo make install   # installs to /usr/local/bin/nanoy
```

---

## Building & Cross-Compiling

To run tests or build locally from a cloned repository:

```sh
git clone https://github.com/dlevinson5/nanoy.git
cd nanoy
make build        # builds static ./bin/nanoy (CGO_ENABLED=0)
make test         # runs go vet and go test
sudo make install # installs to /usr/local/bin/nanoy
```

### Cross-Compiling (Raspberry Pi, Linux, macOS)

#### Supported Targets

| Platform | CPU / Notes | `GOOS` | `GOARCH` | `GOARM` | Release Archive |
|---|---|---|---|---|---|
| **Raspberry Pi** (64-bit OS) | Pi 3 / 4 / 5 / Zero 2 W (`aarch64`) | `linux` | `arm64` | — | `nanoy_linux_arm64.tar.gz` |
| **Raspberry Pi** (32-bit ARMv7) | Pi 2 / 3 / 4 (`armv7l`) | `linux` | `arm` | `7` | `nanoy_linux_armv7.tar.gz` |
| **Raspberry Pi** (32-bit ARMv6) | Pi 1 / Zero / Zero W (`armv6l`) | `linux` | `arm` | `6` | `nanoy_linux_armv6.tar.gz` |
| **Linux** (64-bit x86) | `x86_64` / `amd64` | `linux` | `amd64` | — | `nanoy_linux_amd64.tar.gz` |
| **Linux** (64-bit ARM) | `aarch64` / `arm64` | `linux` | `arm64` | — | `nanoy_linux_arm64.tar.gz` |
| **macOS / OS X** (Apple Silicon) | M1 / M2 / M3 / M4 (`arm64`) | `darwin` | `arm64` | — | `nanoy_darwin_arm64.tar.gz` |
| **macOS / OS X** (Intel) | `x86_64` (`amd64`) | `darwin` | `amd64` | — | `nanoy_darwin_amd64.tar.gz` |

#### Raspberry Pi

Check `uname -m` on your Raspberry Pi if unsure whether it runs 64-bit (`aarch64`) or 32-bit (`armv7l` / `armv6l`):

```sh
# Raspberry Pi 3 / 4 / 5 / Zero 2 W (64-bit Raspberry Pi OS)
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o bin/nanoy-rpi64 ./src

# Raspberry Pi 2 / 3 / 4 (32-bit Raspberry Pi OS)
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags="-s -w" -o bin/nanoy-rpi-armv7 ./src

# Raspberry Pi 1 / Zero / Zero W (32-bit ARMv6)
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=6 go build -trimpath -ldflags="-s -w" -o bin/nanoy-rpi-armv6 ./src
```

#### Build All Release Archives

To cross-compile all six Linux, Raspberry Pi, and macOS tarballs plus `checksums.txt` into `dist/`:

```sh
make cross
```

## Usage

```sh
nanoy                       # start with untitled.txt
nanoy main.go app.py        # open multiple files tiled in separate windows
nanoy --config ~/my.nanoy a # use an alternate config file
nanoy -v                    # print version
nanoy -h                    # print CLI usage
```

### Keyboard Shortcuts

- **Edit shortcuts (Windows Notepad style)**:
  - `Ctrl-Z`: Undo
  - `Ctrl-Y` / `Ctrl-Shift-Z`: Redo
  - `Ctrl-X`: Cut selection (or current line if nothing is selected) to shared clipboard
  - `Ctrl-C`: Copy selection (or current line if nothing is selected) to shared clipboard
  - `Ctrl-V`: Paste clipboard at cursor (replaces selection if active)
  - `Del`: Delete selection or character at cursor
  - `Ctrl-A`: Select all
  - `Ctrl-F` / `F8`: Find... (`Match case`, `Find Next`, `Find Prev`)
  - `Ctrl-N` / `Alt-W`: Find next
  - `Shift-F8` / `Alt-P`: Find previous
  - `Ctrl-H`: Replace... (`Find what`, `Replace with`, `Find Next`, `Replace`, `Replace All`, `Match case`)
  - `Ctrl-G` / `Alt-G`: Go To line number
  - **Edit → Time/Date**: Insert current time/date at cursor
  - `Shift` + `↑`/`↓`/`←`/`→`/`Home`/`End`/`PgUp`/`PgDn`: Extend text selection
  - `Ctrl-Space` / `Alt-A` (`Esc` then `a`): Toggle selection mark so `↑`/`↓`/`←`/`→`/`Home`/`End`/`PgUp`/`PgDn` extend selection even in terminals that omit `Shift` modifiers (such as default macOS Terminal.app)
  - `Ctrl` + `←`/`→`/`Home`/`End` (and `Ctrl-Shift` + `←`/`→`/`Home`/`End`): Move / select by word or document start/end
- **File & Navigation keys**:
  - `Ctrl-S`: Save (`F7`: Quick Save)
  - `Ctrl-O`: Save as...
  - `Ctrl-W`: Close current window (prompts to save if modified; exits when last window closes)
  - `Ctrl-Q`: Exit all
  - `Alt-C`: Show cursor line/column and detected language
- **Window & IDE keys**:
  - `F1`: Help
  - `F2`: New empty buffer window
  - `F3` / `F4`: Previous / Next window
  - `F5`: Open file list picker
  - `F6`: Open file / browse directory
  - `F7`: Quick Save
  - `F8`: Find...
  - `F9`: Tile windows in grid
  - `F10`: Open menu bar (`Alt-F`, `Alt-E`, `Alt-O`, `Alt-H`)
  - `F11`: Zoom / restore active window
  - `F12`: Open Syntax Colors Configuration Dialog (`~/.nanoy`)
  - `Alt-M`: Move / resize active window with arrow keys (on macOS/non-Windows terminals without `Option=Meta`, press `Esc` followed by `<key>` for any `Alt-<key>` shortcut)

> **macOS Terminal.app note (`Shift` + `↑`/`↓`/`Home`/`End`/`PgUp`/`PgDn`):** By default, Terminal.app only sends Shift modifiers in escape sequences for `Shift+←` and `Shift+→` and omits Shift on `Shift+↑`/`↓`/`Home`/`End`/`PgUp`/`PgDn`. On local macOS sessions, `nanoy` automatically reads the live `Shift` / `Control` modifier state via CoreGraphics so holding `Shift` works out of the box without changing Terminal.app settings. Over SSH from Terminal.app to a remote Linux host, you can either use `Ctrl-Space` (`Alt-A`) to toggle selection mark mode or map those keys in **Terminal → Settings → Profiles → Keyboard** (`Send Text`) to `\033[1;2A`, `\033[1;2B`, `\033[1;2H`, `\033[1;2F`, `\033[5;2~`, and `\033[6;2~`.

### Syntax Color Configuration (`~/.nanoy`)

Default colors are bundled in `src/base_config.json`. Press `F12` (or **Options → Syntax colors...**) to open the configuration dialog:

- Select `Default` or any file extension (`.py`, `.sh`, `.c`, `.cpp`, `.go`, `.rs`, `.ts`, `.js`, etc.), or press `A` (`+ Ext`) to add a new extension.
- Toggle **Dark Mode** (`D`), **Syntax** (`S`), or **Lines** (`L`) at the top of the dialog.
- Use `↑`/`↓` to pick a token role (`Background`, `Normal Text`, `Keyword`, `Type`, `String`, `Comment`, `Number`, `Operator`, `Function`, `Preprocessor`) and `←`/`→` to cycle colors (`B` toggles `bold`).
- Watch the live syntax-highlighted preview update immediately, then press `Enter` or click **Save** to write overrides to `~/.nanoy`.

Example `~/.nanoy` override file (this explicitly enables Dark Mode):

```json
{
  "dark_mode": true,
  "syntax_enabled": true,
  "line_numbers": true,
  "tab_size": 4,
  "default_colors": {
    "background": "c235",
    "keyword": "bold yellow"
  },
  "extensions": {
    ".py": {
      "language": "python",
      "colors": {
        "string": "bold cyan",
        "preprocessor": "bold magenta"
      }
    }
  }
}
```

## License

MIT License — see below:

```text
MIT License

Copyright (c) 2026 David Levinson

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
