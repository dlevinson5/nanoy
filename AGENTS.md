# AGENTS.md

Guidance for coding agents and contributors working in `nanoy`.

## Project Overview

`nanoy` is a multi-window terminal text editor written in **100% pure Go** (`CGO_ENABLED=0`, Go 1.21, **zero external dependencies**). It pairs classic `nano` editing shortcuts with a **Borland C++ / Turbo Vision 2.0** multi-window terminal UI (menus, stippled desktop, drop shadows, overlapping/tiled/zoomed windows, bottom tab strip, function-key bar, SGR mouse support, modal dialogs, built-in syntax highlighting, and `~/.nanoy` configuration).

Before designing, planning, or adding new features, consult [docs/SPEC.md](docs/SPEC.md) for the complete specification of the UI chrome, theme palettes, keybindings, dialogs, editor semantics, configuration format, and feature extension checklists.

## Adding Functionality (Superpowers Workflow)

When adding new features or functionality to `nanoy`, use the **superpowers** skills/workflow:
- **Design first (`brainstorming`)**: Explore requirements, consult [docs/SPEC.md](docs/SPEC.md) and existing conventions, and agree on the design before writing implementation code.
- **Plan (`writing-plans`)**: Consult [docs/SPEC.md](docs/SPEC.md) (including its Feature Extension Checklists, keybinding/theme rules, and dialog specs) when planning new features, and break multi-step changes into concrete tasks referencing exact files, symbols, and tests.
- **Implement with TDD (`test-driven-development`, `executing-plans` / `subagent-driven-development`)**: Write failing tests in `src/nanoy_test.go` first, implement minimal clean changes, and keep each step verified.
- **Verify (`verification-before-completion`)**: Always run Go linting (`gofmt -l src/`, `make vet`, `go fix -diff ./src` if supported, and any available linters such as `golangci-lint`, `staticcheck`, or IDE inspections via `jetbrains_air_ide` `get_file_problems --errorsOnly false`), fix all lint and build warnings, and run `make test && make build` to confirm all checks pass before reporting work complete.

## GitHub Branches, Pull Requests, and Build Number

- Manage features and other changes on separate GitFlow-style branches named `<type>/<YYYY-MM-DD>/<branch-description>`, using the current local date without a time and a short, hyphenated description (for example, `feature/2026-12-12/add-search`). Use an appropriate type such as `feature`, `release`, or `hotfix`.
- Before starting a new feature, ask the user about creating a separate branch and obtain approval before creating or switching branches. Do not commit directly to a shared branch unless explicitly instructed.
- When preparing a GitHub change without a supplied commit description, use `Update nanoy: <brief summary of changes>` as the default commit subject.
- When asked to push changes, prepare a default pull request title of `Update nanoy: <brief summary of changes>` and a description with `Summary` and `Verification` sections describing the actual changes and checks performed, unless the user supplies them. Do not create a pull request unless explicitly requested.
- The About dialog build number is `buildNumber` in `src/ui.go`, initially `1000`; increment it by exactly one for each subsequent change set prepared for GitHub. Repeated local builds and tests do not increment it.
- Do not commit or push unless explicitly requested.

## Repository Layout

- `go.mod` — Go 1.21 module (`github.com/dlevinson5/nanoy`), zero third-party packages.
- `Makefile` — Build, `go vet`, `go test`, install, and 6-target release cross-compilation.
- `README.md` — End-user documentation, install steps (Linux & OS X/macOS), shortcuts, `~/.nanoy` schema.
- `nanoy.sh` — Installer script for Linux and macOS.
- `docs/SPEC.md` — Authoritative technical and UI specification derived from the codebase.
- `src/` — Single `main` Go package:
  - `main.go` — CLI flags (`-h`, `-v`, `--config`), startup config load, `exitErr` panic boundary, `runEventLoop`.
  - `util.go` — UTF-8 rune-safe string helpers (`runeLen`, `runeAt`, `runeSlice`, `runePad`, `runeIdx`).
  - `term.go` — Raw TTY lifecycle (`stty`/`ioctl`), `SIGWINCH`/`SIGTERM`/`SIGHUP`, `front`/`back` cell buffer diffing (`flush`), 256-color SGR style interning & shading (`tryStyle`, `shadeStyle`), key & SGR mouse decoder (`decode`, `inkey`).
  - `config.go` & `base_config.json` — Embedded default config (`//go:embed base_config.json`), `~/.nanoy` / `NANOY_CONFIG` partial merge, `setDarkMode`, color palettes, extension/shebang language detection, sample snippets.
  - `highlight.go` — Line-by-line stateful syntax scanner (`highlightLine`, `langSpecs`) for 8 languages (`python`, `bash`, `c`, `cpp`, `go`, `rust`, `typescript`, `javascript`).
  - `editor.go` — `editorWin` buffer model, load/save, undo stack (`maxUndo = 100`), shared clipboard (`CB`/`cbHasData`), search/goto, incremental highlight cache (`lineRoles`, `invalidateHL`).
  - `ui.go` — Themes (`classicTheme`, `darkTheme`), desktop/window/menu/bar compositor (`draw`, `drawwin`), menus (`domenu`), modal widgets (`panel`, `drawbtn`, `ask`, `ynCancel`, `pick`, `note`), Windows 11-style Open File dialog (`openFileDialog`), Syntax Colors dialog (`configDialog`), window tiling/cascading/keyboard move-resize (`kmove`), mouse handler, `act` dispatcher, and `runEventLoop`.
  - `nanoy_test.go` — Unit and headless end-to-end terminal tests.

## Commands

Run from `/Users/dave/git/nanoy`:

```sh
make vet     # go vet ./src
make test    # go vet ./src && go test -v ./src
make build   # CGO_ENABLED=0 static binary -> bin/nanoy
make cross   # cross-compile linux/{amd64,arm64,armv7,armv6} & darwin/{amd64,arm64} -> dist/
```

Always run Go linting (`gofmt -l src/`, `make vet`, `go fix -diff ./src` if supported, and any available Go linters such as `golangci-lint`, `staticcheck`, or IDE inspections via `jetbrains_air_ide` `get_file_problems --errorsOnly false`), fix all lint and build warnings, and run `make test && make build` before reporting work complete.

## Non-Negotiable Technical Guidelines

1. **Zero external dependencies & `CGO_ENABLED=0`**:
   - Never add third-party modules to `go.mod`. Everything must use the Go standard library only.
   - Maintain **Go 1.21** compatibility (`go.mod` specifies `go 1.21`). For example, do **not** use `t.Chdir` (Go 1.24+); use `os.Getwd()` / `os.Chdir` with `defer` in tests.
   - Keep `CGO_ENABLED=0` clean (no cgo imports).

2. **Rune-safe indexing everywhere in text/UI logic**:
   - Buffer columns (`v.col`, `v.lft`), input cursors (`p`, `vo`), menu widths, and truncation MUST use `runeLen`, `runeAt`, `runeSlice`, `runePad`, and `runeIdx` from `src/util.go`—never byte lengths/slices on user text.
   - `putText` replaces control runes (`< 32`) with spaces and clips to `[0, cols)` / `[0, rows)`.

3. **Terminal & Exit Safety**:
   - Never call `os.Exit` inside `ui.go` / `editor.go` / `term.go`; exit the editor loop via `panic(exitErr(code))` so `runCLI`'s `defer tty(false)` restores terminal state and mouse tracking cleanly.
   - Only `SIGWINCH`, `SIGTERM`, and `SIGHUP` are trapped in `tty(true)` (only when `in == os.Stdin`). Tests replace `in` and `out`, so keep TTY/ioctl guards checking `in == io.Reader(os.Stdin)`.

4. **Theme & Look-and-Feel Rules**:
   - **Classic Mode is default** (`"dark_mode": false` in `src/base_config.json`, `"background": "c17"`, `"comment": "c7"`).
   - **No blue or cyan in `darkTheme`**: Dark Mode chrome uses neutral dark greys (`c233`–`c238`) with bright white (`bold white` or `c232 on_c255`) for active tabs, selected items, default buttons, shortcut badges, and active headers. Only `msgBar` (`on_c124` red), `tabDirty` (`bold yellow`), and `winDrag` (`bold green`) carry semantic status hues.
   - **Do NOT use `bold black` on light backgrounds**: Terminal emulators such as macOS Terminal / iTerm2 often render `bold black` as dark grey when "Use bright colors for bold text" is enabled. Use `c232 on_c255` for crisp dark text on bright white backgrounds.
   - **Preserve Classic Mode (`classicTheme`)**: Keep the authentic Turbo Vision blue/silver/cyan/green look intact when `dark_mode: false`. Use `setDarkMode(cfg, on)` so toggling preserves custom non-default user `Background` and `Comment` values.
   - **Live preview support**: Any dialog or UI that previews Dark Mode changes before saving must use `previewDarkMode` and `curTheme()` / `isDarkMode()`.
   - **Menu bars, dropdowns & buttons**: Do **not** highlight the first letter of menu bar labels, dropdown labels, or dialog pushbuttons (`drawbtn` renders labels uniformly with `btn`/`btnDef`), while keeping single-key selection active inside `domenu`.
   - **Consistent window & modal chrome**:
     - Active editor windows use double-line box drawing (`fa`: `╔═╗║╚╝`) with `[■]`, `[↑]`/`[↕]`, and `└─`/`─┘` grips; inactive windows use single-line (`fi`: `┌─┐│└┘`); moving/resizing windows use single-line green (`winDrag`).
     - Modals use `panel(r, c, h, w, title)`, 256-color `shadow(...)` (`shadeRect` 0.5), and `drawbtn(...)` with `btnShadow` half-blocks (`▄`, `▀`).
     - Dialogs must remain usable down to modest terminal sizes (clamp `w`/`h` against `cols`/`rows`) and support both keyboard (`Tab`/`Shift-Tab` across all controls/buttons, arrows, `Enter`, `Esc`) and SGR mouse clicks/scroll.

5. **Keybinding & Conflict Awareness**:
   - Note existing global bindings in `handleEditorKey` and `fkMap`:
     - `F1`–`F12` are dispatched globally via `fkMap` before `handleEditorKey` (only inside modal sub-loops like `domenu`, `openFileDialog`, `configDialog`, `ask`, `pick`, `note`, `ynCancel`, `kmove` are keys captured locally).
     - `Ctrl-N` and `Alt-W` trigger `findnext` (`Alt-W` does **not** open the Window menu).
     - `Alt-F`, `Alt-E`, `Alt-O`, `Alt-H` open `File`, `Edit`, `Options`, `Help` menus respectively.
     - `F10` opens menu `0` (`File`).

6. **Syntax Highlighting & Config Rules**:
   - Call `invalidateHL(v, line)` whenever buffer lines change; `lineRoles` maintains a lazy per-line cache (`hlValid`, `hlOut`).
   - `loadConfig()` merges user JSON (`~/.nanoy` or `$NANOY_CONFIG`) over `baseConfigJSON` using pointer booleans (`*bool`) so omitting a boolean preserves the base default (`dark_mode: false`, `syntax_enabled: true`).
   - When adding fields to `Config`, update `base_config.json`, `Config` and the anonymous `user` struct in `loadConfig()`, `cloneConfig` if reference types are added, and `configDialog()` if user-editable.

7. **Testing Conventions (`src/nanoy_test.go`)**:
   - Always isolate config writes with `t.Setenv("NANOY_CONFIG", filepath.Join(t.TempDir(), ".nanoy"))`.
   - For end-to-end tests, use `runNanoy(t, seq, args...)` with `\x00`-delimited key chunks (`chunkReader`), `afterFlush` callbacks to inspect modal/intermediate frames, and `scr(row)` / `back[row*cols+col]` to assert rendered characters and `styleMeta` colors.
   - Always call `resetTerm()` and `resetUI()` when testing rendering directly.
   - Add or update tests in `src/nanoy_test.go` for every new feature, keybinding, dialog, config option, or theme invariant.
