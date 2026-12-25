# nanoy Technical & UI Specification

*Use this specification as the contract when adding features so new functionality matches `nanoy`'s visual identity, interaction model, and technical constraints.*

---

## 1. Architecture & Constraints

- **Runtime**: Pure Go (`go 1.21`), `CGO_ENABLED=0`, zero external dependencies (Go standard library only).
- **Package structure**: Single `package main` in `src/` with clear separation of concerns:
  - `main.go` — CLI argument handling and top-level teardown boundary.
  - `term.go` — Raw TTY control, ANSI/SGR output diffing, 256-color style interning & shading, async key + SGR mouse decoding.
  - `util.go` — Rune-indexed string operations.
  - `config.go` + `base_config.json` — Embedded config defaults, `~/.nanoy` overrides, dark/classic mode defaults, color palettes, language detection.
  - `highlight.go` — Stateful per-line syntax scanner (`langSpecs`, `highlightLine`).
  - `editor.go` — Buffer data model, editing primitives, undo snapshots, search, clipboard, incremental highlight cache.
  - `ui.go` — Theme definitions, screen compositor, window manager, menus, modal dialogs, mouse hit-testing, action dispatcher, event loop.

### 1.1 Lifecycle & Teardown

1. `main()` invokes `os.Exit(runCLI(os.Args[1:]))`.
2. `runCLI` registers `defer tty(false)` and recovers `exitErr` sentinel panics (`type exitErr int`) to set `exitCode`. All quit paths (`closeWin` on last window, `act("quit")`, `eof` in main loop) exit via `panic(exitErr(0))` so raw TTY mode and mouse tracking (`leaveSeq`) are always restored.
3. Terminal raw mode (`stty raw -echo`) sends `enterSeq`:
   - `\x1b[?1049h` (alternate screen)
   - `\x1b[?25l` (hide cursor until `flush` places it)
   - `\x1b[?1000h` (X10 mouse reporting)
   - `\x1b[?1006h` (SGR extended mouse coordinates)
   - Plus `\x1b[?1002h` via `setDrag(true)` (button-motion drag reporting).
4. Terminal size is queried via `ioctl(TIOCGWINSZ)` on `os.Stdin` with fallback to `stty size` (default `80x24` in headless tests). `SIGWINCH` pushes `"resize"` onto `keys`; `SIGTERM`/`SIGHUP` restore TTY and exit `143`.

---

## 2. Screen Grid, Rendering & Style Engine (`term.go`)

### 2.1 Virtual Screen Grid

The terminal viewport (`cols × rows`) is partitioned vertically as follows:

| Row(s) | Region | Renderer |
|---|---|---|
| `0` | Top Menu Bar (`File`, `Edit`, `Window`, `Options`, `Help`) + right-aligned ` nanoy  HH:MM ` (shown when `cols > len(clock) + 20`) | `draw()` |
| `1` .. `rows-3` | Stippled Desktop (`░`) containing all `editorWin` windows in z-order (bottom `W[0]` to top `W[len(W)-1]`) + drop shadows | `draw()` / `drawwin()` |
| `rows-2` | Open-file Tab Strip (`TB` hit spans) | `draw()` |
| `rows-1` | Bottom Function-Key Bar (`bb` / `SB` hit spans) **or** transient Status/Error Message (`MSG`, expires after 3000ms or next key) | `draw()` |

Modal dialogs and dropdown menus overlay the rendered base screen (`draw()` is called each iteration inside modal loops before drawing the modal).

### 2.2 Cell Buffer & Diffing

- `front` and `back` are flat `[]cell` slices (`len = cols * rows`), where `cell{r rune, s uint32}`.
- `putText(r, c, s, st)` converts control runes (`ch < 32`) to `' '` and clips safely to screen bounds.
- `flush()` scans row-major, emits `\x1b[row;colH` only on cursor discontinuities, emits SGR sequence `styles[st]` only on style changes, updates `front`, positions and shows/hides the hardware cursor (`curR >= 0` -> `\x1b[r;cH\x1b[?25h`, else `\x1b[?25l`), writes to `out`, and invokes `afterFlush()` (test hook) if non-nil.

### 2.3 Style Specifier DSL

`tryStyle(spec)` parses space-separated tokens into an interned `uint32` style ID and `cellStyleMeta{attr, fg, bg}`:
- **Attributes**: `bold` (1), `dim` (2), `italic` (4), `ul` (8), `rev` (16).
- **Foreground colors**: `black`, `red`, `green`, `yellow`, `blue`, `magenta`, `cyan`, `white`, `gray` (SGR 90, palette index 8), or `c0`..`c255` (xterm-256 `38;5;N`).
- **Background colors**: `on_<name>` or `on_c0`..`on_c255` (`48;5;N`).
- `style(s)` panics on invalid spec (for static UI theme specs); `safeStyle(s, fallback)` is used for user-configurable styles.

### 2.4 Drop Shadows (`shadow` / `shadeRect`)

- `shadow(r, c, h, w, maxr)` darkens:
  - 2 columns to the right: `(r+1, c+w, min(h-1, maxr-r), 2)` at `amt = 0.5`
  - 1 row below: `(r+h, c+2, 1, w)` at `amt = 0.5` when `r+h <= maxr`
- `shadeStyle(id, amt)` computes the RGB of `fg` and `bg` using `xterm16` + 6×6×6 color cube + 24-step grayscale ramp, scales by `keep = 1 - amt`, maps back to nearest xterm-256 index (`nearest256`), preserves `dim`/`italic`/`ul`, and caches by `(id << 8) | q`. Characters underneath remain visible through the darkened shadow.

---

## 3. Visual Identity & Theme System (`ui.go`)

`nanoy` supports two built-in UI themes selected by `curTheme()` (`previewDarkMode` overrides `cfg.DarkMode` during live preview in `configDialog`).

### 3.1 Theme Tokens (`uiTheme`)

| Token | Role | `darkTheme` (Optional) | `classicTheme` (Default) |
|---|---|---|---|
| `desktop` | Background stipple `░` | `c237 on_c233` | `blue on_c7` |
| `bar` | Top menu bar & bottom bar text | `c250 on_c236` | `black on_c7` |
| `barKey` | Bottom F-key labels (`F1`, `F2`, …) | `bold white on_c236` | `red on_c7` |
| `menuSel` | Active menu title & highlighted dropdown row | `c232 on_c255` | `black on_green` |
| `menuBox` | Dropdown menu background & item text | `c252 on_c236` | `black on_c7` |
| `menuBorder` | Dropdown menu box & separator lines | `c246 on_c236` | `black on_c7` |
| `tabBar` | Inactive bottom window tabs | `c248 on_c234` | `black on_cyan` |
| `tabActive` | Active bottom window tab | `c232 on_c255` | `bold white on_blue` |
| `tabDirty` | Inactive modified (`+`) window tab | `bold yellow on_c234` | `bold yellow on_cyan` |
| `msgBar` | Transient status/error bar (`MSG`) | `bold yellow on_c124` | `bold yellow on_red` |
| `panelFill` | Dialog interior fill & normal text | `c252 on_c236` | `black on_c7` |
| `panelBorder` | Dialog double border & title | `bold white on_c236` | `bold white on_c7` |
| `panelClose` | Dialog `[■]` close icon | `bold white on_c236` | `bold green on_c7` |
| `panelHint` | Dialog footer hint & folder separators | `c245 on_c236` | `c8 on_c7` |
| `btn` | Unfocused button face | `c252 on_c238` | `black on_green` |
| `btnDef` | Focused / default button face | `c232 on_c255` | `bold white on_green` |
| `btnShadow` | Button half-block shadow (`▄`, `▀`) | `c233 on_c236` | `black on_c7` |
| `input` | Text input fields, path bar, current folder row | `bold white on_c234` | `bold white on_blue` |
| `inputArrow` | Input overflow arrows (`◄`, `►`) | `bold white on_c234` | `bold green on_blue` |
| `listItem` | Unselected list rows | `c252 on_c234` | `black on_cyan` |
| `listSel` | Selected row in focused list/pane | `c232 on_c255` | `bold white on_green` |
| `listSelBlur` | Selected row in unfocused list/pane | `bold white on_c238` | `bold white on_blue` |
| `hdr` | Inactive pane/section header | `c248 on_c236` | `bold black on_c7` |
| `hdrActive` | Focused pane header & `[↑]` up button | `bold white on_c236` | `bold blue on_c7` |
| `winBorder` | Inactive editor window single border (`fi`) | `c246` | `c7` |
| `winBorderHot` | Active editor window double border (`fa`) | `bold white` | `bold white` |
| `winIconHot` | Active window `[■]`/`[↑]`/`[↕]` & `└─`/`─┘` grips | `bold white` | `bold green` |
| `winDrag` | Window border during drag or `Alt-M` move/size | `bold green` | `bold green` |
| `gutter` | Line number gutter foreground (on buffer `bg`) | `c244` | `c7` |
| `editorSel` | Active text selection in editor window | `c232 on_c255` | `c232 on_c7` |

### 3.2 Look & Feel Design Rules

1. **Dark Mode purity**: `darkTheme` must contain **no `blue`, `cyan`, or `c24`**. Use neutral greyscale (`c233`–`c238` surfaces, `c244`–`c252` secondary text) and bright white (`bold white` or `c232 on_c255` inverted white pills) for focus/selection/accents.
2. **Bright white pill contrast**: Inverted active items (`menuSel`, `tabActive`, `btnDef`, `listSel`, `editorSel`) use `c232 on_c255` instead of `bold black` so terminals with "bright colors for bold" do not wash black text out to grey.
3. **Uniform menu & button labels**: Top menu titles (`mn`), dropdown items (`domenu`), and dialog pushbuttons (`drawbtn`) render all characters of the label in a single uniform style (no first-letter highlighting).
4. **Window frame states**:
   - Border style composes theme foreground (`winBorder`/`winBorderHot`/`winDrag`) onto the buffer's resolved `cs.Background`.
   - Active (`hot`) window: double border (`╔═╗║╚╝`), centered ` title [*]` (when `w >= 16`, truncated to `w-15`), window number `v.n` at `c+w-7`, `[■]` at `c+2..c+4`, `[↑]`/`[↕]` at `c+w-5..c+w-3` (when `w >= 12`), resize grips `└─` and `─┘` at bottom corners (when `w >= 6`), vertical scrollbar thumb `▓` on right edge when `len(v.lines) > vh`.
   - Inactive window: single border (`┌─┐│└┘`), no icons/grips.
   - Moving/resizing (`DRG` or `KMV == v.n`): single border (`┌─┐│└┘`) colored with `th.winDrag`.
5. **Dialog anatomy (`panel` + `drawbtn`)**:
   - Double border (`╔═╗║╚╝`), `[■]` close button at top-left `(r, c+2..c+4)`, centered `" "+title+" "` truncated to `w-10`, drop shadow `shadow(r, c, h, w, rows-1)`.
   - Pushbuttons (`drawbtn(r, c, lbl, def)`) render `"  " + lbl + "  "` uniformly with `btn`/`btnDef`, and draw `▄` at `(r, c+bw)` and `▀`×`bw` at `(r+1, c+1)` using `btnShadow`.
   - **Pressed look**: `drawbtn` records each button in `btnReg` (reset by `panel`). On activation (click, Enter, Space, hotkey) dialogs call `pressBtnAt(r, c)` or `pressDefBtn()`, which redraw the button one cell right over its shadow (shadow cells restored to `panelFill`), flush, and hold for `pressDelay` (150 ms; clicks are reported on button-down, so the hold is what makes the pressed look visible) before the dialog acts.

---

## 4. Input Decoding, Keybindings & Mouse Model

### 4.1 Key & Mouse Normalization (`term.go`)

- Control bytes `1..26` map to `ctrl-a`..`ctrl-z`, except: `13`/`10` -> `"enter"`, `9` -> `"tab"`, `127` -> `"bs"`, `0` -> `"ctrl-space"`, `27` -> `"esc"` (when alone). Byte `8` (`0x08`) maps to `"ctrl-h"`.
- `ESC <rune>` (non-`[`, non-`O`) -> `"alt-<rune>"` (ASCII `A`–`Z` normalized to lowercase, with `alt-enter`, `alt-tab`, `alt-bs`, `alt-esc` special cases). In the main editor loop (`runEventLoop`), a standalone `Esc` sets a one-shot Meta prefix so `Esc` followed by `<key>` in a separate read also dispatches `"alt-<lower-rune>"` (pressing `Esc` again cancels).
- CSI / SS3 sequences map arrows (`up`, `down`, `left`, `right`), `home`, `end`, `pgup`, `pgdn`, `ins`, `del`, `shift-tab` (`Z`), `f1`..`f12` (both `OP`–`OS`/`[11~`–`[14~` and `[15~`–`[24~`), with CSI/SS3 modifier codes (including Kitty/CSI-u `:event` sub-parameters, Lock bits, `modifyOtherKeys`, CSI `u`, and `rxvt` shifted/ctrl variants). On local macOS TTY sessions (`shift_darwin.go` / `shift_darwin.s`), `want()` also checks `CGEventSourceFlagsState` via a zero-cgo dynamic trampoline so terminals like Apple Terminal.app that strip `Shift`/`Ctrl` from navigation keys still emit `shift-...` / `ctrl-shift-...`.
- SGR mouse `<bt;x;yM|m` converts 1-based `(x, y)` to 0-based `mouseR = y-1`, `mouseC = x-1` and emits `"click"`, `"rclick"`, `"drag"`, `"release"`, `"wheelup"`, `"wheeldown"`.

### 4.2 Global & Editor Keybindings

**Function Keys (`fkMap`)**:
- `F1` -> `help` | `F2` -> `new` | `F3` -> `prev` | `F4` -> `next`
- `F5` -> `list` | `F6` -> `open` | `F7` -> `save` | `F8` -> `search`
- `F9` -> `tile` | `F10` -> `menu` | `F11` -> `zoom` | `F12` -> `config`

*(Bottom bar `bb` displays `F1 Help`, `F2 New`, `F3 Prev`, `F4 Next`, `F5 List`, `F6 Open`, `F7 Save`, `F8 Find`, `F9 Tile`, `F10 Menu`, `F12 Colors` as space permits.)*

**Editor Bindings (`handleEditorKey`)**:
- **File/App**: `Ctrl-S` (`save`), `Ctrl-O` (`writeout`), `Ctrl-W` (`close`), `Ctrl-Q` (`quit`).
- **Edit (Windows Notepad style)**: `Ctrl-Z` (`undo`), `Ctrl-Y` / `Ctrl-Shift-Z` (`redo`), `Ctrl-X` (`cut`), `Ctrl-C` (`copy`), `Ctrl-V` (`paste`), `Del` (`delete`), `Ctrl-F` (`search`), `Ctrl-N` / `Alt-W` (`findnext`), `Shift-F8` / `Alt-P` (`findprev`), `Ctrl-H` (`replace`), `Ctrl-G` / `Alt-G` (`goto`), `Ctrl-A` (`selectall`), `Alt-C` (`pos`).
- **View/Menus**: `Ctrl-L` (`redraw`), `Alt-M` (`move` / resize mode), `Alt-F` (File menu), `Alt-E` (Edit menu), `Alt-O` (Options menu), `Alt-H` (Help menu).
- **Navigation, Selection & Editing**: Arrows (left/right wrap across line ends or collapse selection), `Home`, `End`, `PgUp`, `PgDn`, `Ctrl-Left`/`Ctrl-Right` (word), `Ctrl-Home`/`Ctrl-End` (document), `Shift+...` variants (extend selection), `Ctrl-Space`/`Alt-A` (`mark`, toggle selection mark mode for navigation keys), `Enter`/`Shift-Enter` (`splitLine`, replaces selection), `Backspace`/`Shift-BS` (`backspace`, deletes selection), `Del`/`Shift-Del` (`deleteChar`, deletes selection), `Tab` (`insertTab`, replaces selection), single printable rune (`insertTextAtCursor`, replaces selection).

### 4.3 Main Screen Mouse Model (`mouse`)

- `r == 0`: Clicking a menu title opens `domenu(i)`.
- `r == rows-2`: Clicking a tab span `TB` focuses that window (`selnum`).
- `r == rows-1`: Clicking a bottom bar span `SB` invokes `act(s.act)`.
- Window `v = hit(r, c)` (topmost hit):
  - Focuses `v` (`focus(v)`).
  - Title bar `r == v.r`: if already active (`wasHot`) and `v.w >= 12`, clicking `[■]` (`c+2..c+4`) closes `v`, clicking `[↑]`/`[↕]` (`c+w-5..c+w-3`) zooms/restores `v`; otherwise if `!v.zm`, starts `"move"` drag.
  - Bottom/left/right border (`r == v.r+v.h-1 || c == v.c || c == v.c+v.w-1`): unzooms and starts `"size"` drag (minimum `16×5`).
  - Interior: places cursor (`v.row`, `v.col`) accounting for `gutterWidth(v)` and scroll offsets (`v.top`, `v.lft`) and starts `"sel"` drag selection (`release` normalizes zero-length selection).
  - `wheelup`/`wheeldown` over any window scrolls `v.top` by 3 lines and clamps cursor inside viewport.

---

## 5. Menus & Dialog Specifications (`ui.go`)

### 5.1 Menu Bar & Dropdowns (`mn`, `mi`, `domenu`)

Menus:
0. **File**: `New file` (`F2`), `Open file...` (`F6`), `Save` (`F7`), `Save as...` (`C-o`), `-`, `Close window` (`C-w`), `Exit all` (`C-q`).
1. **Edit**: `Undo` (`C-z`), `Redo` (`C-y`), `-`, `Cut` (`C-x`), `Copy` (`C-c`), `Paste` (`C-v`), `Delete` (`Del`), `-`, `Find...` (`C-f`), `Find next` (`C-n`), `Find previous` (`S-F8`), `Replace...` (`C-h`), `Go To...` (`C-g`), `-`, `Select all` (`C-a`), `Time/Date`.
2. **Window**: `Next window` (`F4`), `Previous window` (`F3`), `Select window...` (`F5`), `-`, `Tile in a grid` (`F9`), `Tile stacked`, `Tile side by side`, `Cascade`, `Zoom / restore` (`F11`), `Move / resize with keys` (`Alt-M`).
3. **Options**: `Syntax colors...` (`F12`), `Dark mode` (`[x]`/`[ ]`), `Syntax highlighting` (`[x]`/`[ ]`), `Line numbers` (`[x]`/`[ ]`), `Redraw screen` (`C-l`).
4. **Help**: `Keys and mouse` (`F1`), `About`.

Behavior:
- `Left`/`Right` switches top menus; `Up`/`Down` skips `"-"` separators; `Enter` executes; `Esc`/`F10` cancels; typing a single character runs the first item whose raw `it.label` starts with that letter (case-insensitive).
- Mouse click/drag on items updates highlight and timestamp `ct`; mouse release on an item enforces a 90ms highlight flash (`goRun`) before returning `action`.
- `Help -> About` shows the application version and `buildNumber`; the initial build number is `1000` and it increments by one for each subsequent GitHub change set.

### 5.2 Standard & Find/Replace Modal Primitives

- `ask(ttl, lbl, init) (string, bool)`: Centered `8`-row modal with horizontally scrolling input (`◄`/`►`), `OK` & `Cancel` buttons. `Tab`/`Shift-Tab` cycles `input <-> OK <-> Cancel` (`Left`/`Right` toggles between buttons, `Space`/`Enter` activates focused button, `Enter` on input submits `OK`). Supports `Home`/`Ctrl-A`, `End`/`Ctrl-E`, `Ctrl-U` (clear), `BS`, `Del`, `Esc`, click-to-focus input, and outside-click cancel.
- `findDialog(v)`: Centered `10`-row Find modal (`Find what:`, `[ ] Match case` via `Alt-C`/click/`Space`, `Find Next`, `Find Prev`, `Cancel`) with `Tab`/`Shift-Tab` cycling all 5 controls, pre-filled with single-line selection or `Q`.
- `replaceDialog(v)`: Centered `13`-row Replace modal (`Find what:`, `Replace with:`, `[ ] Match case`, `Find Next`, `Replace`, `Replace All`, `Cancel`) with `Tab`/`Shift-Tab` cycling all 7 controls and live editor updates behind the dialog.
- `ynCancel(q) int` / `yn(q) bool`: Centered `7`-row `Confirm` dialog with `Yes`, `No`, `Cancel` buttons (`Tab`/`Shift-Tab`/`Left`/`Right` move focus across `Yes -> No -> Cancel`; `Enter`/`Space` activates focused button; hotkeys `y`/`Y` -> `1`, `n`/`N` -> `0`, `Esc`/`Ctrl-C`/close/outside -> `-1`).
- `pick(ttl, items, sel) int`: Centered scrollable list selector; arrows, `PgUp`/`PgDn`, `Home`/`End`, wheel, first-letter jump, click item to return index, `Esc`/outside -> `-1`.
- `fileChangedDialog(v) bool`: Centered `8`-row `File Changed` dialog shown by `checkDiskChanges()` when a window's file was modified on disk. `Reload` (`r`/`R`, returns `true`) discards local changes and reloads; `Keep` (`k`/`K`, `Esc`/`Ctrl-C`/close, returns `false`) retains the buffer. `Tab`/`Shift-Tab`/`Left`/`Right` toggle focus (default `Keep`); `Enter`/`Space` activates the focused button.
- `note(ttl, lines)`: Centered scrollable read-only viewer (`Up`/`Down`/`PgUp`/`PgDn`/wheel scroll; any other key or click closes).

### 5.3 Windows 11-Style Open File Dialog (`openFileDialog()`)

- **Entry points**: `open` (`F6` / `File -> Open file...`) starts in `pane = 2` (`File name:` input).
- **Dimensions**: `w = max(42, min(cols-2, 78))`, `h = max(13, min(rows-2, 22))`, centered.
- **Layout**:
  - `r+1`: `[↑]` parent button (`hdrActive`) + current directory path bar (`input`, left-truncated with `…`).
  - `r+2`: Column headers (`Folders` on left width `leftW = max(14, min(25, (w-5)/3))`; `Name` / `Size` on right width `rightW`). Active pane uses `hdrActive`; inactive uses `hdr`.
  - `r+3 .. r+h-7` (`listH` rows):
    - **Left pane (`pane = 0`)**: `buildFolderTree(curDir)` — `~ Home` + existing `Desktop`/`Documents`/`Downloads`, separator (`─`), ancestor chain root -> `curDir` (`▸` / `▾`), sorted child directories (`▸ name`). Current dir row uses `th.input` (`curFolderSt`); selected row uses `listSel` when focused (`pane == 0`) or `listSelBlur` when unfocused.
    - **Right pane (`pane = 1`)**: `readDirEntries(curDir)` — `../` (`<UP>`), sorted directories (`▸ name/`, `<DIR>`), sorted files (`  name`, `formatFileSize`: `B`/`K`/`M`/`G`), following symlinks via `os.Stat`. Empty folder displays `(empty folder)`. Uses `listSel` when `pane == 1`, `listSelBlur` otherwise.
  - `r+h-6`: Horizontal divider `───┴───`.
  - `r+h-5`: `File name:` label (`hdrActive` when `pane == 2`) + horizontally scrolling input (`inW = max(8, c+w-2-inC)`).
  - `r+h-3`: `Open` (`btnDef` unless Cancel focused) & `Cancel` buttons.
  - `r+h-1` border: Footer hint `Tab:Pane ↑↓:Browse Enter:Open Esc:Cancel`.
- **Interactions**:
  - `Tab` / `Shift-Tab` cycles all controls: `Folders (0) -> Name list (1) -> File name (2) -> Open (3/0) -> Cancel (3/1)`.
  - In pane `1`, moving selection onto a file syncs its name into `fileInput` (`syncInputFromRight`). `Backspace` navigates to parent directory.
  - `Enter` / `Open` (`Space` on buttons): in pane `0`, loads selected folder; in pane `1`, enters dir or opens file; in pane `2`/`3`, resolves `fileInput` (`expandUserPath` `~`, relative to `curDir`, `filepath.Clean`): if directory, navigates into it and clears `fileInput`; otherwise `openWin(target)` and close dialog. If `fileInput` is empty, acts on `entries[rightIdx]`.
  - Mouse: `[↑]` goes up; single-click left folder loads immediately; single-click right selects (+ syncs if file); double-click (`< 600ms`) right enters dir or opens file; wheel scrolls whichever pane the cursor is over; typing a single char jumps by first letter in panes `0`/`1` or inserts in pane `2`.

### 5.4 Syntax Colors Configuration Dialog (`configDialog()`, `F12`)

- Clones `cfg` into `work`, binds `previewDarkMode = &work.DarkMode` (`defer` clears it) so `draw()` behind the dialog previews theme changes live. Pre-selects the active window's extension if matched.
- **Dimensions**: `w = min(cols-2, 76)`, `h = min(rows-2, 22)`, centered.
- **Regions**:
  - `r+1`: Interactive toggles (`[x]`/`[ ]` `Dark` (`D`), `Syntax` (`S`), `Lines` (`L`)), `Tab:<n>`, `Target: <tgt> (<lang>)`.
  - Left pane (`pane = 0`, width `16`): `Extensions` (`Default` + `sortedExtensions(work)`).
  - Right pane top (`pane = 1`): `roleOrder` rows with `< color >`, `*` (override/Default) or `def` (inherited), and ` Sample ` live swatch. `←`/`→` or `Space` cycles `bgPalette` (for `RoleBackground`) or `fgPalette` (all other roles); `B` toggles `bold`.
  - Right pane bottom: `Preview (<lang>):` rendering `sampleSnippet(lang)` through `highlightLine` with `eff` colors.
  - `r+h-3` (`pane = 2`): `Save`, `+ Ext` (`A` hotkey: `ask` extension -> `pick` language), `Reset Ext`, `Reset All`, `Cancel`. `Tab`/`Shift-Tab` cycles `Extensions (0) -> Token Color (1) -> Save -> + Ext -> Reset Ext -> Reset All -> Cancel`.
  - `Enter` on panes `0`/`1` (or `Save`) applies `cfg = work`, invalidates `hlValid = 0` on all open windows, writes `~/.nanoy` (`NANOY_CONFIG`), and shows status message.

---

## 6. Editor Buffers & Window Management (`editor.go`, `ui.go`)

- **Buffer state (`editorWin`)**: `id`, `n` (lowest unused 0-based window number), rect (`r, c, h, w`), `zm` (zoomed), `sr` (saved unzoomed rect), `filename`, `lines []string`, `row, col`, `top, lft`, `dirty`, `selActive`, `selR, selC`, `hlValid`, `hlOut`, `undo []undoSnap` (max `100`), `redo []undoSnap`.
- **Open & Deduplication**: `openWin(path)` focuses an existing window if `path` or `filepath.Abs(path)` matches; otherwise allocates lowest free `n`. The very first window (`len(W) == 0`) opens zoomed (`zm = true`). Line endings `\r\n` normalize to `\n` on load; files save joined with `\n` (`0644`).
- **External Change Detection**: `openWin`, `saveBuffer`, and `reloadFromDisk` record `v.disk = statDisk(path)` (`diskStamp`: mod time + size). `runEventLoop` calls `checkDiskChanges()` at most every `diskCheckMS` (`1000`) ms while idle (never inside modal loops). For each window where `diskChanged(v)` is true (file created or modified; deletions and untitled buffers are ignored) the window is focused and `fileChangedDialog` is shown. Reload calls `reloadFromDisk` (replaces lines, clears `dirty`/selection/undo/redo, resets the highlight cache). Keep refreshes the stamp (no re-prompt until the next external change) and marks the buffer `dirty` since it now differs from disk.
- **Line Numbers Gutter**: Enabled by `cfg.LineNumbers`; width is `max(3, digits(len(lines))) + 1` (0 when disabled).
- **Selection, Clipboard, Undo/Redo**: `CB` + `cbHasData` is shared across all windows (Cut/Copy copy `selectedText(v)`; Paste inserts inline at cursor and replaces active selection). Every mutating op calls `pushUndo(v)` (clearing `v.redo`) and `invalidateHL(v, row)`. `popUndo`/`popRedo` preserve cursor, selection, and `dirty` state.
- **Search & Replace (`findNextInWin`, `findPrevInWin`, `replaceCurrentInWin`, `replaceAllInWin`)**: Wrap-around rune-based search with optional `matchCase` highlighting matched text as a selection; Replace All uses a single undo snapshot.
- **Window Layouts**:
  - `tile(0)`: Grid (`nc = ceil(sqrt(n))`), `tile(1)`: Stacked (`nc = 1`), `tile(2)`: Side-by-side (`nc = n`).
  - `cascade()`: Resets windows to staggered `defrect(i)` offsets (`m = i % 6`).
  - `kmove()` (`Alt-M`): Modal loop moving window with arrows/`hjkl` and resizing with `Shift+Arrows`/`Alt+Arrows`/`HJKL`/`+-<>`.

---

## 7. Syntax Highlighting Engine (`highlight.go`)

- **Token Roles (`roleOrder`)**: `background`, `normal`, `keyword`, `type`, `string`, `comment`, `number`, `operator`, `function`, `preprocessor`.
- **Supported Languages (`langSpecs`)**:
  - `python`: `#` comments, `"""`/`'''` multi-line strings with `r/f/b/u` 1–2 char prefixes, `@decorator` -> `RolePreprocessor`.
  - `bash`: `#!` shebang -> `RolePreprocessor`, `#` comments (at col 0 or after space/tab/`;`), backtick strings, `$VAR`/`${VAR}`/`$1`/`$?` -> `RolePreprocessor`, single-quoted strings ignore `\` escapes.
  - `c` / `cpp`: `//` & `/* */` comments, leading `#...` directives -> `RolePreprocessor`.
  - `go`: `//` & `/* */` comments, leading `//go:...` directives -> `RolePreprocessor`, multi-line backtick raw strings (no `\` escapes).
  - `rust`: `//` & **nested** `/* /* */ */` comments (`nest` depth), `#[...]` / `#![...]` attributes -> `RolePreprocessor`, `ident!` macros -> `RolePreprocessor`, `'a` lifetimes -> `RoleType`, `r"..."`/`r#"..."#` raw strings.
  - `typescript` / `javascript`: `//` & `/* */` comments, multi-line backtick template strings, `@decorator` -> `RolePreprocessor`.
- **Common scanner rules**: Hex (`0x`), binary/octal (`0b`/`0o`), floats + scientific notation + `_` separators + alphanumeric suffixes (`42u32`, `10n`) -> `RoleNumber`; identifier followed by optional spaces + `(` -> `RoleFunction` (when not keyword/type/builtin); operators `+-*/%=<>!&|^~?:.;,()[]{}` -> `RoleOperator`.
- **Incremental caching (`lineRoles`)**: Caches `hlOut[i]` end-of-line `hlState` up to `v.hlValid`; editing line `k` calls `invalidateHL(v, k)` without rescanning lines `< k`.

---

## 8. Configuration Schema & Merging (`config.go`, `base_config.json`)

- **Location**: `$NANOY_CONFIG` if non-empty, else `~/.nanoy` (fallback `.nanoy`).
- **Defaults (`src/base_config.json`, embedded at compile time)**:
  - `dark_mode`: `false`
  - `syntax_enabled`: `true`
  - `line_numbers`: `false`
  - `tab_size`: `4`
  - `default_colors`: `background: "c17"`, `normal: "bold white"`, `keyword: "bold yellow"`, `type: "bold cyan"`, `string: "bold green"`, `comment: "c7"`, `number: "bold magenta"`, `operator: "cyan"`, `function: "yellow"`, `preprocessor: "bold red"`.
  - Built-in extension mappings: `.py`, `.pyw`, `.pyi`, `.sh`, `.bash`, `.zsh`, `.bashrc`, `.zshrc`, `.c`, `.h`, `.cpp`, `.cc`, `.cxx`, `.hpp`, `.hh`, `.hxx`, `.go`, `.rs`, `.ts`, `.tsx`, `.mts`, `.cts`, `.js`, `.jsx`, `.mjs`, `.cjs`.
- **Merge Semantics (`loadConfig`)**:
  - Uses `*bool` for `dark_mode`, `syntax_enabled`, `line_numbers` so configs omitting `dark_mode` use the bundled default `false`.
  - If `user.DarkMode != nil`, calls `setDarkMode(base, *user.DarkMode)` before merging `user.DefaultColors`, switching `c17`↔`c235` and `c7`↔`c246` only when at the opposite mode's default.
  - Per-extension entries normalize to lowercase with leading `.` (`normalizeExt`) and merge over `base.Extensions`.
- **Language Detection (`detectLanguage`)**:
  1. Exact match on lowercase dotfile name (e.g. `.bashrc`) or `filepath.Ext` in `cfg.Extensions`.
  2. First-line `#!` shebang inspection (`python` -> `"python"`; `bash`/`zsh`/`/sh` -> `"bash"`; `node`/`deno`/`bun` -> `"javascript"`).
  3. Fallback `"text"` (disables syntax tokenization while still applying `DefaultColors.Background` / `Normal`).

---

## 9. CLI, Build & Testing (`main.go`, `Makefile`, `nanoy_test.go`)

- **CLI**:
  - `-h`, `--help`: Prints usage & exits 0.
  - `-v`, `--version`: Prints `nanoy 1.2 (go)` & exits 0.
  - `--config <path>`: Sets `NANOY_CONFIG` for the session (exits 1 if missing argument).
  - Positional file args: Opening 0 files starts with `untitled.txt`; opening >1 files auto-tiles (`tile(0)`) and focuses `W[0]`.
- **Testing Harness (`nanoy_test.go`)**:
  - `runNanoy(t, keysIn, args...)` swaps `in`/`out` with `chunkReader` (`\x00`-separated byte chunks) and `bytes.Buffer`, calls `resetTerm()` + `resetUI()`, and executes `runCLI`.
  - `afterFlush` allows deterministic inspection of modal/transient screens (`Open File`, `domenu`, etc.) right after `flush()`.

---

## 10. Feature Extension Checklists

- **Adding a Menu Action / Command**:
  1. Add `menuItem{label, action, key}` to `mi` in `ui.go` (do **not** highlight first letters).
  2. Handle `action` in `act(a)` and bind any F-key (`fkMap` / `bb`) or editor shortcut (`handleEditorKey`), checking for conflicts with `Alt-O`, `Alt-W`, `Alt-F`, `Alt-E`, `Alt-H`, `Alt-M`.
  3. Update `helpLines` in `ui.go` and `README.md` if user-facing.
- **Adding a Modal Dialog**:
  1. Render via `draw()`, `hideCurs()` (or `setCurs` for active input), `th := curTheme()`, `panel(...)`, and `drawbtn(...)`; call `pressBtnAt`/`pressDefBtn` before acting on a button activation.
  2. Use `th.panelFill`, `th.hdr`/`th.hdrActive`, `th.input`, `th.listItem`/`th.listSel`/`th.listSelBlur`—never hardcode colors.
  3. Clamp dimensions to `cols`/`rows`, handle `eof`, `esc`, `release`/`drag` ignore, and mouse close `[■]` + outside click.
- **Adding a Theme Token**:
  1. Add field to `uiTheme` and populate both `classicTheme` and `darkTheme` (no `blue`/`cyan`/`c24` in `darkTheme`; prefer `bold white` or `c232 on_c255` for bright white).
  2. Assert theme invariants in `TestDarkModeDefaultAndToggle`.
- **Adding a Language**:
  1. Add `*langSpec` to `langSpecs` in `highlight.go` and extensions to `src/base_config.json`.
  2. Add language name to `langs` in `configDialog()` (`addExtension`) and add a snippet in `sampleSnippet()` (`config.go`).
  3. Add unit tests in `TestConfigBaseAndOverride` and `TestSyntaxHighlighting`.
- **Adding a `Config` Option**:
  1. Add field to `base_config.json`, `Config`, and `loadConfig()`'s `user` struct (use `*bool` for booleans).
  2. Expose toggle/editor in `Options` menu (`mi[3]`, `mlabel`, `act`) and/or `configDialog()` if appropriate.
  3. Add persistence + default tests in `src/nanoy_test.go`.
