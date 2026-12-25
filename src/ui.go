package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const ver = "1.2"
const buildNumber = 1005

var (
	fa = [6]string{"╔", "═", "╗", "║", "╚", "╝"}
	fi = [6]string{"┌", "─", "┐", "│", "└", "┘"}
	mn = []string{"File", "Edit", "Window", "Options", "Help"}
)

type menuItem struct {
	label  string
	action string
	key    string
}

var mi = [][]menuItem{
	{
		{"New file", "new", "F2"},
		{"Open file...", "open", "F6"},
		{"Save", "save", "F7"},
		{"Save as...", "writeout", "C-o"},
		{"-", "", ""},
		{"Close window", "close", "C-w"},
		{"Exit all", "quit", "C-q"},
	},
	{
		{"Undo", "undo", "C-z"},
		{"Redo", "redo", "C-y"},
		{"-", "", ""},
		{"Cut", "cut", "C-x"},
		{"Copy", "copy", "C-c"},
		{"Paste", "paste", "C-v"},
		{"Delete", "delete", "Del"},
		{"-", "", ""},
		{"Find...", "search", "C-f"},
		{"Find next", "findnext", "C-n"},
		{"Find previous", "findprev", "S-F8"},
		{"Replace...", "replace", "C-h"},
		{"Go To...", "goto", "C-g"},
		{"-", "", ""},
		{"Select all", "selectall", "C-a"},
		{"Time/Date", "timedate", ""},
	},
	{
		{"Next window", "next", "F4"},
		{"Previous window", "prev", "F3"},
		{"Select window...", "list", "F5"},
		{"-", "", ""},
		{"Tile in a grid", "tile", "F9"},
		{"Tile stacked", "tileh", ""},
		{"Tile side by side", "tilev", ""},
		{"Cascade", "cascade", ""},
		{"Zoom / restore", "zoom", "F11"},
		{"Move / resize with keys", "move", "Alt-M"},
	},
	{
		{"Syntax colors...", "config", "F12"},
		{"Dark mode", "toggledark", ""},
		{"Syntax highlighting", "togglesyn", ""},
		{"Line numbers", "toggleln", ""},
		{"Redraw screen", "redraw", "C-l"},
	},
	{
		{"Keys and mouse", "help", "F1"},
		{"About", "about", ""},
	},
}

var bb = [][3]string{
	{"F1", "Help", "help"},
	{"F2", "New", "new"},
	{"F3", "Prev", "prev"},
	{"F4", "Next", "next"},
	{"F5", "List", "list"},
	{"F6", "Open", "open"},
	{"F7", "Save", "save"},
	{"F8", "Find", "search"},
	{"F9", "Tile", "tile"},
	{"F10", "Menu", "menu"},
	{"F12", "Colors", "config"},
}

var fkMap = map[string]string{
	"f1": "help", "f2": "new", "f3": "prev", "f4": "next",
	"f5": "list", "f6": "open", "f7": "save", "f8": "search",
	"f9": "tile", "f10": "menu", "f11": "zoom", "f12": "config",
}

var helpLines = []string{
	"  NANOY: Borland C++ / Turbo Vision style multi-window text editor",
	"",
	"  EDIT SHORTCUTS (Windows Notepad style)",
	"    Ctrl-Z   Undo                      Ctrl-Y   Redo",
	"    Ctrl-X   Cut selection             Ctrl-C   Copy selection",
	"    Ctrl-V   Paste                     Del      Delete selection / char",
	"    Ctrl-A   Select all                Ctrl-F   Find...",
	"    Ctrl-N   Find next (or Alt-W)      S-F8     Find previous (or Alt-P)",
	"    Ctrl-H   Replace...                Ctrl-G   Go To line...",
	"    Shift+Arrows / Home / End / PgUp / PgDn   Extend text selection",
	"    Ctrl-Space / Alt-A   Toggle selection mark (for macOS Terminal)",
	"    Ctrl+Left / Ctrl+Right / Ctrl+Home / Ctrl+End   Word / doc move",
	"",
	"  FILE & NAVIGATION SHORTCUTS",
	"    Ctrl-S   Save                      Ctrl-O   Save as...",
	"    Ctrl-W   Close window              Ctrl-Q   Exit all",
	"    Alt-C    Show cursor line/col/lang",
	"",
	"  WINDOW & IDE SHORTCUTS",
	"    F1 Help      F2 New file      F3 Prev window   F4 Next window",
	"    F5 List      F6 Open file     F7 Quick Save    F8 Find",
	"    F9 Tile      F10 Menu bar     F11 Zoom/restore F12 Syntax Colors (~/.nanoy)",
	"    Alt-M Move/resize with arrows        Esc <key> Meta/Alt fallback (macOS)",
	"    Alt-F / Alt-E / Alt-O / Alt-H  Open menu directly",
	"",
	"  MOUSE",
	"    Click & drag inside    Focus window, place cursor, or select text",
	"    Drag title bar         Move window (when unzoomed)",
	"    Drag edge or └─ / ─┘   Resize window",
	"    [■] / [↑] / [↕]        Close window (with save prompt) or zoom/restore",
	"    Scroll wheel           Scroll buffer vertically",
	"    Bottom tabs / bar      Switch open files or run F-key actions",
	"",
	"  SYNTAX HIGHLIGHTING & ~/.nanoy",
	"    Languages: Python, Bash, C/C++, Go, Rust, TypeScript, JavaScript",
	"    Press F12 (Options -> Syntax colors...) to customize per-extension colors",
	"    and save overrides to ~/.nanoy.",
}

type dragState struct {
	v          *editorWin
	mode       string
	dr, dc, dl int
	ew, el, eh bool
}

type tabSpan struct {
	x0, x1 int
	num    int
}

type btnSpan struct {
	x0, x1 int
	act    string
}

var (
	W               []*editorWin
	MSG             = ""
	MT              int64
	DRG             *dragState
	TB              []tabSpan
	SB              []btnSpan
	DIRTY           = true
	MO              = -1
	MX              = calcMX()
	KMV             = -1
	previewDarkMode *bool
)

type uiTheme struct {
	desktop      string
	bar          string
	barKey       string
	menuSel      string
	menuBox      string
	menuBorder   string
	tabBar       string
	tabActive    string
	tabDirty     string
	msgBar       string
	panelFill    string
	panelBorder  string
	panelClose   string
	panelHint    string
	btn          string
	btnDef       string
	btnShadow    string
	input        string
	inputArrow   string
	listItem     string
	listSel      string
	listSelBlur  string
	hdr          string
	hdrActive    string
	winBorder    string
	winBorderHot string
	winIconHot   string
	winDrag      string
	gutter       string
	editorSel    string
}

var classicTheme = uiTheme{
	desktop:      "blue on_c7",
	bar:          "black on_c7",
	barKey:       "red on_c7",
	menuSel:      "black on_green",
	menuBox:      "black on_c7",
	menuBorder:   "black on_c7",
	tabBar:       "black on_cyan",
	tabActive:    "bold white on_blue",
	tabDirty:     "bold yellow on_cyan",
	msgBar:       "bold yellow on_red",
	panelFill:    "black on_c7",
	panelBorder:  "bold white on_c7",
	panelClose:   "bold green on_c7",
	panelHint:    "c8 on_c7",
	btn:          "black on_green",
	btnDef:       "bold white on_green",
	btnShadow:    "black on_c7",
	input:        "bold white on_blue",
	inputArrow:   "bold green on_blue",
	listItem:     "black on_cyan",
	listSel:      "bold white on_green",
	listSelBlur:  "bold white on_blue",
	hdr:          "bold black on_c7",
	hdrActive:    "bold blue on_c7",
	winBorder:    "c7",
	winBorderHot: "bold white",
	winIconHot:   "bold green",
	winDrag:      "bold green",
	gutter:       "c7",
	editorSel:    "c232 on_c7",
}

var darkTheme = uiTheme{
	desktop:      "c237 on_c233",
	bar:          "c250 on_c236",
	barKey:       "bold white on_c236",
	menuSel:      "c232 on_c255",
	menuBox:      "c252 on_c236",
	menuBorder:   "c246 on_c236",
	tabBar:       "c248 on_c234",
	tabActive:    "c232 on_c255",
	tabDirty:     "bold yellow on_c234",
	msgBar:       "bold yellow on_c124",
	panelFill:    "c252 on_c236",
	panelBorder:  "bold white on_c236",
	panelClose:   "bold white on_c236",
	panelHint:    "c245 on_c236",
	btn:          "c252 on_c238",
	btnDef:       "c232 on_c255",
	btnShadow:    "c233 on_c236",
	input:        "bold white on_c234",
	inputArrow:   "bold white on_c234",
	listItem:     "c252 on_c234",
	listSel:      "c232 on_c255",
	listSelBlur:  "bold white on_c238",
	hdr:          "c248 on_c236",
	hdrActive:    "bold white on_c236",
	winBorder:    "c246",
	winBorderHot: "bold white",
	winIconHot:   "bold white",
	winDrag:      "bold green",
	gutter:       "c244",
	editorSel:    "c232 on_c255",
}

func isDarkMode() bool {
	if previewDarkMode != nil {
		return *previewDarkMode
	}
	if cfg != nil {
		return cfg.DarkMode
	}
	return false
}

func curTheme() uiTheme {
	if isDarkMode() {
		return darkTheme
	}
	return classicTheme
}

func calcMX() []int {
	r := make([]int, 0, len(mn))
	x := 1
	for _, nm := range mn {
		r = append(r, x)
		x += runeLen(nm) + 3
	}
	return r
}

func resetUI() {
	W = nil
	MSG = ""
	MT = 0
	DRG = nil
	TB = nil
	SB = nil
	DIRTY = true
	MO = -1
	MX = calcMX()
	KMV = -1
	previewDarkMode = nil
	resetEditor()
}

func nowMS() int64 {
	return time.Now().UnixMilli()
}

func say(t string) {
	MSG = t
	MT = nowMS() + 3000
}

func defrect(k int) [4]int {
	hh := max(6, rows-3)
	h := min(max(8, (hh*3)/4), hh)
	w := min(max(24, (cols*3)/4), cols)
	m := k % 6
	return [4]int{min(1+m, max(1, 1+hh-h)), min(m*3, max(0, cols-w)), h, w}
}

func findWin(n int) *editorWin {
	for _, w := range W {
		if w.n == n {
			return w
		}
	}
	return nil
}

func sortedWins() []*editorWin {
	ws := make([]*editorWin, len(W))
	copy(ws, W)
	sort.Slice(ws, func(i, j int) bool { return ws[i].n < ws[j].n })
	return ws
}

func activeWin() *editorWin {
	if len(W) == 0 {
		return nil
	}
	return W[len(W)-1]
}

func focus(x *editorWin) {
	nw := make([]*editorWin, 0, len(W)+1)
	for _, w := range W {
		if w.n != x.n {
			nw = append(nw, w)
		}
	}
	nw = append(nw, x)
	W = nw
}

func openWin(path string) *editorWin {
	// If already open, focus existing window
	if path != "" {
		abs, err := filepath.Abs(path)
		for _, w := range W {
			if w.filename == path {
				focus(w)
				return w
			}
			if err == nil && w.filename != "" {
				if wabs, e2 := filepath.Abs(w.filename); e2 == nil && wabs == abs {
					focus(w)
					return w
				}
			}
		}
	}
	nn := 0
	for findWin(nn) != nil {
		nn++
	}
	g := defrect(nn)
	first := len(W) == 0
	if first {
		g = [4]int{1, 0, max(5, rows-3), max(16, cols)}
	}
	fn := path
	if fn == "" {
		fn = "untitled.txt"
	}
	stamp := statDisk(path)
	lines, status := loadBuffer(path)
	v := &editorWin{
		disk:     stamp,
		id:       nn + 1,
		n:        nn,
		r:        g[0],
		c:        g[1],
		h:        g[2],
		w:        g[3],
		zm:       first,
		sr:       defrect(nn),
		filename: fn,
		lines:    lines,
	}
	focus(v)
	if status != "" {
		say(status)
	}
	return v
}

func selnum(n int) {
	if x := findWin(n); x != nil {
		focus(x)
	} else {
		say(fmt.Sprintf("No window %d", n))
	}
}

func cyc(d int) {
	ws := sortedWins()
	if len(ws) < 2 {
		return
	}
	at := 0
	topN := W[len(W)-1].n
	for j, x := range ws {
		if x.n == topN {
			at = j
			break
		}
	}
	focus(ws[(at+d+len(ws))%len(ws)])
}

func closeWin(x *editorWin, force bool) bool {
	if x == nil {
		return false
	}
	if !force && x.dirty {
		ans := ynCancel(fmt.Sprintf("Save modified buffer %s?", winTitle(x)))
		if ans < 0 {
			return false
		}
		if ans == 1 {
			if !writeOutPrompt(x, x.filename == "" || x.filename == "untitled.txt") {
				return false
			}
		}
	}
	nw := make([]*editorWin, 0, len(W))
	for _, w := range W {
		if w.n != x.n {
			nw = append(nw, w)
		}
	}
	W = nw
	if len(W) == 0 {
		panic(exitErr(0))
	}
	return true
}

func relayout() {
	hh := max(5, rows-3)
	for _, x := range W {
		if x.zm {
			x.r = 1
			x.c = 0
			x.h = hh
			x.w = cols
		} else {
			x.w = max(16, min(x.w, cols))
			x.h = max(5, min(x.h, hh))
			x.c = max(0, min(x.c, cols-x.w))
			x.r = max(1, min(x.r, 1+hh-x.h))
		}
		ensureVisible(x)
	}
}

func zoomx(x *editorWin) {
	if x == nil {
		return
	}
	if x.zm {
		x.r, x.c, x.h, x.w = x.sr[0], x.sr[1], x.sr[2], x.sr[3]
		x.zm = false
	} else {
		x.sr = [4]int{x.r, x.c, x.h, x.w}
		x.zm = true
	}
	relayout()
}

func tile(mode int) {
	ws := sortedWins()
	n := len(ws)
	if n == 0 {
		return
	}
	hh := max(5, rows-3)
	nc := 1
	if mode == 2 {
		nc = n
	} else if mode == 0 {
		for nc*nc < n {
			nc++
		}
	}
	nr := (n + nc - 1) / nc
	for i, x := range ws {
		ri := i / nc
		ci := i % nc
		inrow := nc
		if ri == nr-1 {
			inrow = n - ri*nc
		}
		x.r = 1 + (ri*hh)/nr
		x.h = 1 + ((ri+1)*hh)/nr - x.r
		x.c = (ci * cols) / inrow
		x.w = ((ci+1)*cols)/inrow - x.c
		x.zm = false
	}
	relayout()
}

func cascade() {
	ws := sortedWins()
	for i, x := range ws {
		g := defrect(i)
		x.r, x.c, x.h, x.w = g[0], g[1], g[2], g[3]
		x.zm = false
	}
	relayout()
}

func shadow(r, c, h, w, maxr int) {
	rh := max(0, min(h-1, maxr-r))
	if rh > 0 {
		shadeRect(r+1, c+w, rh, 2, 0.5)
	}
	if r+h <= maxr {
		shadeRect(r+h, c+2, 1, w, 0.5)
	}
}

func drawwin(v *editorWin, hot bool) {
	hh := rows - 3
	w := v.w
	h := v.h
	shadow(v.r, v.c, h, w, hh)

	th := curTheme()
	firstLine := ""
	if len(v.lines) > 0 {
		firstLine = v.lines[0]
	}
	cs, lang := resolveColors(v.filename, firstLine, cfg)
	bg := cs.Background
	normSt := composeStyle(cs.Normal, bg)
	gutterSt := composeStyle(th.gutter, bg)

	fillRect(v.r+1, v.c+1, h-2, w-2, normSt)

	gw := gutterWidth(v)
	vh, vw := innerDims(v)
	roleStyle := map[TokenRole]uint32{}
	getRoleStyle := func(role TokenRole) uint32 {
		if st, ok := roleStyle[role]; ok {
			return st
		}
		fg := cs.get(role)
		if fg == "" {
			fg = cs.Normal
		}
		st := composeStyle(fg, bg)
		roleStyle[role] = st
		return st
	}

	synOn := cfg != nil && cfg.SyntaxEnabled && lang != "text"
	selStart, selEnd, selOk := selectionBounds(v)
	selSt := style(th.editorSel)
	for i := 0; i < vh; i++ {
		lineIdx := v.top + i
		if lineIdx >= len(v.lines) {
			break
		}
		screenR := v.r + 1 + i
		if gw > 0 {
			numStr := fmt.Sprintf("%*d ", gw-1, lineIdx+1)
			putText(screenR, v.c+1, runeSlice(numStr, 0, w-2), gutterSt)
		}
		line := v.lines[lineIdx]
		rs := []rune(line)
		if v.lft < len(rs) {
			end := min(len(rs), v.lft+vw)
			lineHasSel := selOk && lineIdx >= selStart.row && lineIdx <= selEnd.row
			if !synOn && !lineHasSel {
				putText(screenR, v.c+1+gw, string(rs[v.lft:end]), normSt)
			} else {
				var roles []TokenRole
				if synOn {
					roles = lineRoles(v, lineIdx, lang)
				}
				for col := v.lft; col < end; col++ {
					ch := rs[col]
					if ch < 32 {
						ch = ' '
					}
					st := normSt
					if selOk && isSelectedCell(selStart, selEnd, lineIdx, col) {
						st = selSt
					} else if synOn {
						role := RoleNormal
						if col < len(roles) {
							role = roles[col]
						}
						st = getRoleStyle(role)
					}
					back[screenR*cols+v.c+1+gw+(col-v.lft)] = cell{ch, st}
				}
			}
		}
		if selOk && lineIdx >= selStart.row && lineIdx < selEnd.row && len(rs) >= v.lft && len(rs) < v.lft+vw {
			back[screenR*cols+v.c+1+gw+(len(rs)-v.lft)] = cell{' ', selSt}
		}
	}

	dragging := (DRG != nil && DRG.v.n == v.n) || KMV == v.n
	f := fi
	fst := composeStyle(th.winBorder, bg)
	ist := fst
	if dragging {
		f = fi
		fst = composeStyle(th.winDrag, bg)
		ist = fst
	} else if hot {
		f = fa
		fst = composeStyle(th.winBorderHot, bg)
		ist = composeStyle(th.winIconHot, bg)
	}
	putText(v.r, v.c, f[0]+strings.Repeat(f[1], max(0, w-2))+f[2], fst)
	ti := fmt.Sprintf(" %s ", winDisplayTitle(v))
	if w >= 16 {
		maxw := w - 15
		if runeLen(ti) > maxw {
			ti = runeSlice(ti, 0, maxw)
		}
		tx := v.c + (w-runeLen(ti))/2
		putText(v.r, tx, ti, fst)
	} else {
		ti = runeSlice(fmt.Sprintf(" %d ", v.n), 0, max(0, w-2))
		putText(v.r, v.c+1, ti, fst)
	}
	if w >= 16 {
		putText(v.r, v.c+w-7, strconv.Itoa(v.n), fst)
	}
	if hot && w >= 12 {
		putText(v.r, v.c+2, "[", fst)
		putText(v.r, v.c+3, "■", ist)
		putText(v.r, v.c+4, "]", fst)
		zi := "↑"
		if v.zm {
			zi = "↕"
		}
		putText(v.r, v.c+w-5, "[", fst)
		putText(v.r, v.c+w-4, zi, ist)
		putText(v.r, v.c+w-3, "]", fst)
	}
	thumbR := -1
	if len(v.lines) > vh && h > 2 {
		thumbR = v.r + 1 + (v.top*(h-3))/max(1, len(v.lines)-vh)
	}
	for i := 0; i < h-2; i++ {
		putText(v.r+1+i, v.c, f[3], fst)
		rchar := f[3]
		if v.r+1+i == thumbR {
			rchar = "▓"
		}
		putText(v.r+1+i, v.c+w-1, rchar, fst)
	}
	putText(v.r+h-1, v.c, f[4]+strings.Repeat(f[1], max(0, w-2))+f[5], fst)
	if hot && w >= 6 {
		putText(v.r+h-1, v.c, "└─", ist)
		putText(v.r+h-1, v.c+w-2, "─┘", ist)
	}
	if hot {
		cr := v.r + 1 + (v.row - v.top)
		cc := v.c + 1 + gw + (v.col - v.lft)
		if cr >= v.r+1 && cr < v.r+h-1 && cc >= v.c+1+gw && cc < v.c+w-1 {
			setCurs(cr, cc)
		}
	}
}

func draw() {
	cls()
	hideCurs()
	th := curTheme()
	deskSt := style(th.desktop)
	stipple := strings.Repeat("░", max(0, cols))
	for r := 0; r < rows-3; r++ {
		putText(r+1, 0, stipple, deskSt)
	}
	barSt := style(th.bar)
	barKeySt := style(th.barKey)
	menuSelSt := style(th.menuSel)
	fillRect(0, 0, 1, cols, barSt)
	for i, nm := range mn {
		s := " " + nm + " "
		if i == MO {
			putText(0, MX[i], s, menuSelSt)
		} else {
			putText(0, MX[i], s, barSt)
		}
	}
	tm := time.Now().Format("15:04")
	tx := fmt.Sprintf(" nanoy  %s ", tm)
	if cols > runeLen(tx)+20 {
		putText(0, cols-runeLen(tx), tx, barSt)
	}

	tabBarSt := style(th.tabBar)
	tabActiveSt := style(th.tabActive)
	tabDirtySt := style(th.tabDirty)
	fillRect(rows-2, 0, 1, cols, tabBarSt)
	TB = nil
	x := 1
	cur := -1
	if aw := activeWin(); aw != nil {
		cur = aw.n
	}
	for _, v := range sortedWins() {
		mk := " "
		if v.n == cur {
			mk = "*"
		}
		mod := ""
		if v.dirty {
			mod = "+"
		}
		s := fmt.Sprintf(" %d%s%s%s ", v.n, mk, winTitle(v), mod)
		s = runeSlice(s, 0, min(runeLen(s), 24))
		st := tabBarSt
		if v.n == cur {
			st = tabActiveSt
		} else if v.dirty {
			st = tabDirtySt
		}
		putText(rows-2, x, s, st)
		slen := runeLen(s)
		TB = append(TB, tabSpan{x0: x, x1: x + slen, num: v.n})
		x += slen + 1
	}
	for _, v := range W {
		drawwin(v, v.n == cur)
	}
	sr := rows - 1
	if MSG != "" {
		putText(sr, 0, runePad(" "+MSG, cols), style(th.msgBar))
	} else {
		fillRect(sr, 0, 1, cols, barSt)
		SB = nil
		sx := 1
		sp := 0
		if cols >= 90 {
			sp = 1
		}
		gap := 1
		if cols >= 100 {
			gap = 2
		}
		for _, b := range bb {
			klen := runeLen(b[0])
			llen := runeLen(b[1])
			tw := klen + sp + llen
			if sx+tw > cols {
				break
			}
			putText(sr, sx, b[0], barKeySt)
			putText(sr, sx+klen+sp, b[1], barSt)
			SB = append(SB, btnSpan{x0: sx, x1: sx + tw, act: b[2]})
			sx += tw + gap
		}
	}
}

func menuat(c int) int {
	for i, nm := range mn {
		if c >= MX[i] && c < MX[i]+runeLen(nm)+2 {
			return i
		}
	}
	return -1
}

func mlabel(it menuItem) string {
	switch it.action {
	case "toggledark":
		if isDarkMode() {
			return "[x] " + it.label
		}
		return "[ ] " + it.label
	case "togglesyn":
		if cfg != nil && cfg.SyntaxEnabled {
			return "[x] " + it.label
		}
		return "[ ] " + it.label
	case "toggleln":
		if cfg != nil && cfg.LineNumbers {
			return "[x] " + it.label
		}
		return "[ ] " + it.label
	}
	return it.label
}

func domenu(start int) string {
	miIdx := start
	ii := 0
	var ct int64
	goRun := false
	for {
		MO = miIdx
		draw()
		hideCurs()
		its := mi[miIdx]
		mw := 0
		for _, it := range its {
			mw = max(mw, runeLen(mlabel(it))+runeLen(it.key))
		}
		mw += 8
		mc := min(MX[miIdx], cols-mw-2)
		mc = max(0, mc)
		th := curTheme()
		menuBoxSt := style(th.menuBox)
		menuBorderSt := style(th.menuBorder)
		menuSelSt := style(th.menuSel)
		shadow(1, mc, len(its)+2, mw, rows-1)
		fillRect(1, mc, len(its)+2, mw, menuBoxSt)
		drawBox(1, mc+1, len(its)+2, mw-2, menuBorderSt)
		for i, it := range its {
			if it.label == "-" {
				putText(2+i, mc+1, "├"+strings.Repeat("─", max(0, mw-4))+"┤", menuBorderSt)
			} else {
				st := menuBoxSt
				if i == ii {
					st = menuSelSt
				}
				lb := mlabel(it)
				putText(2+i, mc+2, runePad(" "+lb, mw-4), st)
				if it.key != "" {
					putText(2+i, mc+mw-runeLen(it.key)-3, it.key, st)
				}
			}
		}
		flush()
		if goRun {
			if dt := nowMS() - ct; dt < 90 {
				time.Sleep(time.Duration(90-dt) * time.Millisecond)
			}
			MO = -1
			return its[ii].action
		}
		k, ok := inkey(100)
		if !ok {
			continue
		}
		if k == "eof" {
			MO = -1
			return ""
		}
		switch k {
		case "esc", "f10":
			MO = -1
			return ""
		case "left":
			miIdx = (miIdx + len(mn) - 1) % len(mn)
			ii = 0
			ct = 0
		case "right":
			miIdx = (miIdx + 1) % len(mn)
			ii = 0
			ct = 0
		case "up", "down":
			dir := 1
			if k == "up" {
				dir = -1
			}
			for range its {
				ii = (ii + dir + len(its)) % len(its)
				if its[ii].label != "-" {
					break
				}
			}
			ct = 0
		case "enter":
			if its[ii].label != "-" {
				MO = -1
				return its[ii].action
			}
		case "click", "drag":
			at := menuat(mouseC)
			if mouseR == 0 && at >= 0 {
				miIdx = at
				ii = 0
				ct = 0
			} else if mouseR >= 2 && mouseR < 2+len(its) && mouseC >= mc+1 && mouseC < mc+mw-1 {
				j := mouseR - 2
				if its[j].label != "-" {
					ii = j
					ct = nowMS()
				}
			} else if k == "click" {
				MO = -1
				return ""
			}
		case "release":
			at := menuat(mouseC)
			if mouseR == 0 && at >= 0 {
				continue
			} else if mouseR >= 2 && mouseR < 2+len(its) && mouseC >= mc+1 && mouseC < mc+mw-1 {
				j := mouseR - 2
				if its[j].label != "-" {
					if ii != j || ct == 0 {
						ct = nowMS()
					}
					ii = j
					goRun = true
				}
			} else if mouseR >= 1 && mouseR <= 2+len(its) && mouseC >= mc && mouseC < mc+mw {
				continue
			} else {
				MO = -1
				return ""
			}
		default:
			if runeLen(k) == 1 {
				lk := strings.ToLower(k)
				for _, it := range its {
					if it.label != "-" && strings.ToLower(runeAt(it.label, 0)) == lk {
						MO = -1
						return it.action
					}
				}
			}
		}
	}
}

func panel(r, c, h, w int, ttl string) {
	th := curTheme()
	btnReg = btnReg[:0]
	shadow(r, c, h, w, rows-1)
	fillRect(r, c, h, w, style(th.panelFill))
	hd := strings.Repeat("═", max(0, w-2))
	pst := style(th.panelBorder)
	putText(r, c, "╔"+hd+"╗", pst)
	for i := 0; i < h-2; i++ {
		putText(r+1+i, c, "║", pst)
		putText(r+1+i, c+w-1, "║", pst)
	}
	putText(r+h-1, c, "╚"+hd+"╝", pst)
	putText(r, c+2, "[", pst)
	putText(r, c+3, "■", style(th.panelClose))
	putText(r, c+4, "]", pst)
	mt := runeSlice(" "+ttl+" ", 0, max(0, w-10))
	putText(r, c+(w-runeLen(mt))/2, mt, pst)
}

type btnRec struct {
	r, c, w int
	lbl     string
	def     bool
}

// btnReg records the buttons drawn since the last panel() so that a button
// activation can animate the button being pressed.
var btnReg []btnRec

func drawbtn(r, c int, lbl string, def bool) int {
	th := curTheme()
	s := "  " + lbl + "  "
	bw := runeLen(s)
	st := style(th.btn)
	if def {
		st = style(th.btnDef)
	}
	putText(r, c, s, st)
	sh := style(th.btnShadow)
	putText(r, c+bw, "▄", sh)
	putText(r+1, c+1, strings.Repeat("▀", bw), sh)
	btnReg = append(btnReg, btnRec{r, c, bw, lbl, def})
	return bw
}

// pressBtn animates a button being pressed: the face slides one cell right
// over its shadow, the shadow disappears, and the frame is held briefly.
func pressBtn(b btnRec) {
	th := curTheme()
	fillRect(b.r, b.c, 2, b.w+1, style(th.panelFill))
	st := style(th.btn)
	if b.def {
		st = style(th.btnDef)
	}
	putText(b.r, b.c+1, "  "+b.lbl+"  ", st)
	flush()
	time.Sleep(pressDelay)
}

var pressDelay = 150 * time.Millisecond

// pressBtnAt presses the button drawn under screen cell (r, c), if any.
func pressBtnAt(r, c int) {
	for _, b := range btnReg {
		if r == b.r && c >= b.c && c < b.c+b.w {
			pressBtn(b)
			return
		}
	}
}

// pressDefBtn presses the currently highlighted (default/focused) button.
func pressDefBtn() {
	for _, b := range btnReg {
		if b.def {
			pressBtn(b)
			return
		}
	}
}

func ask(ttl, lbl, init string) (string, bool) {
	s := init
	p := runeLen(s)
	focus := 0 // 0: input, 1: OK, 2: Cancel
	for {
		draw()
		hideCurs()
		th := curTheme()
		w := min(cols-4, max(44, runeLen(lbl)+6))
		r := rows/2 - 4
		c := (cols - w) / 2
		panel(r, c, 8, w, ttl)
		lblSt := style(th.panelFill)
		if focus == 0 {
			lblSt = style(th.hdrActive)
		}
		putText(r+2, c+2, runeSlice(lbl, 0, w-4), lblSt)
		iw := w - 4
		vo := max(0, p-(iw-2))
		drawInputField(r+3, c+2, iw, s, p, focus == 0)
		okc := c + w - 22
		cnc := c + w - 13
		okw := drawbtn(r+5, okc, "OK", focus != 2)
		cnw := drawbtn(r+5, cnc, "Cancel", focus == 2)
		flush()
		k, ok := inkey(100)
		if !ok || k == "release" || k == "drag" {
			continue
		}
		switch {
		case k == "eof" || k == "esc":
			return "", false
		case k == "tab":
			focus = (focus + 1) % 3
		case k == "shift-tab":
			focus = (focus + 2) % 3
		case k == "enter":
			pressDefBtn()
			if focus == 2 {
				return "", false
			}
			return s, true
		case k == "click":
			if mouseR == r && mouseC >= c+2 && mouseC <= c+4 {
				return "", false
			} else if mouseR == r+3 && mouseC >= c+2 && mouseC < c+2+iw {
				focus = 0
				p = min(runeLen(s), vo+(mouseC-(c+2)))
			} else if mouseR == r+5 && mouseC >= okc && mouseC < okc+okw {
				pressBtnAt(mouseR, mouseC)
				return s, true
			} else if mouseR == r+5 && mouseC >= cnc && mouseC < cnc+cnw {
				pressBtnAt(mouseR, mouseC)
				return "", false
			} else if mouseR < r || mouseR >= r+8 || mouseC < c || mouseC >= c+w {
				return "", false
			}
		case focus == 0:
			editInputKey(&s, &p, k)
		case focus >= 1 && (k == "left" || k == "right"):
			if focus == 1 {
				focus = 2
			} else {
				focus = 1
			}
		case focus >= 1 && k == " ":
			pressDefBtn()
			if focus == 2 {
				return "", false
			}
			return s, true
		}
	}
}

func drawInputField(r, c, iw int, s string, p int, focused bool) {
	th := curTheme()
	vo := max(0, p-(iw-2))
	putText(r, c, runePad(runeSlice(s, vo), iw), style(th.input))
	if vo > 0 {
		putText(r, c, "◄", style(th.inputArrow))
	}
	if runeLen(s)-vo > iw {
		putText(r, c+iw-1, "►", style(th.inputArrow))
	}
	if focused {
		setCurs(r, c+min(iw-1, p-vo))
	}
}

func editInputKey(s *string, p *int, k string) bool {
	switch {
	case k == "bs" && *p > 0:
		*s = runeSlice(*s, 0, *p-1) + runeSlice(*s, *p)
		*p--
		return true
	case k == "del":
		*s = runeSlice(*s, 0, *p) + runeSlice(*s, *p+1)
		return true
	case k == "left":
		*p = max(0, *p-1)
		return true
	case k == "right":
		*p = min(runeLen(*s), *p+1)
		return true
	case k == "home" || k == "ctrl-a":
		*p = 0
		return true
	case k == "end" || k == "ctrl-e":
		*p = runeLen(*s)
		return true
	case k == "ctrl-u":
		*s = ""
		*p = 0
		return true
	case runeLen(k) == 1:
		*s = runeSlice(*s, 0, *p) + k + runeSlice(*s, *p)
		*p++
		return true
	}
	return false
}

func findDialog(v *editorWin) {
	if v == nil {
		return
	}
	q := Q
	if sel := selectedText(v); sel != "" && !strings.Contains(sel, "\n") {
		q = sel
	}
	p := runeLen(q)
	mc := matchCase
	focus := 0 // 0: query, 1: match case, 2: Find Next, 3: Find Prev, 4: Cancel

	runSearch := func(forward bool) {
		if q == "" {
			return
		}
		Q = q
		matchCase = mc
		var ok bool
		if forward {
			ok = findNextInWin(v, q, mc)
		} else {
			ok = findPrevInWin(v, q, mc)
		}
		if !ok {
			say(fmt.Sprintf("Cannot find %q", q))
		}
	}

	for {
		draw()
		hideCurs()
		th := curTheme()
		w := min(cols-4, 52)
		if w < 30 {
			w = max(20, cols-2)
		}
		h := min(rows-2, 10)
		r := max(1, (rows-h)/2)
		c := max(0, (cols-w)/2)
		panel(r, c, h, w, "Find")

		lblSt := style(th.panelFill)
		if focus == 0 {
			lblSt = style(th.hdrActive)
		}
		putText(r+1, c+2, runeSlice("Find what:", 0, w-4), lblSt)
		iw := max(8, w-4)
		drawInputField(r+2, c+2, iw, q, p, focus == 0)

		mcChk := "[ ] Match case"
		if mc {
			mcChk = "[x] Match case"
		}
		mcSt := style(th.panelFill)
		if focus == 1 {
			mcSt = style(th.hdrActive)
		}
		putText(r+4, c+2, runeSlice(mcChk, 0, w-4), mcSt)

		btns := []string{"Find Next", "Find Prev", "Cancel"}
		gap := 2
		if w < 46 {
			gap = 1
		}
		bx := c + 2
		type btnBox struct{ x0, x1 int }
		boxes := make([]btnBox, len(btns))
		btnY := min(r+h-3, r+6)
		for i, lbl := range btns {
			isDef := (focus == i+2) || (focus < 2 && i == 0)
			bw := drawbtn(btnY, bx, lbl, isDef)
			boxes[i] = btnBox{bx, bx + bw}
			bx += bw + gap
		}

		putText(r+h-1, c+2, runeSlice("Tab:Next  Enter:Find Next  Esc:Cancel", 0, max(0, w-4)), style(th.panelHint))
		flush()

		k, ok := inkey(100)
		if !ok || k == "release" || k == "drag" {
			continue
		}
		switch {
		case k == "eof" || k == "esc":
			return
		case k == "tab":
			focus = (focus + 1) % 5
		case k == "shift-tab":
			focus = (focus + 4) % 5
		case k == "alt-c":
			mc = !mc
		case k == "click":
			if mouseR == r && mouseC >= c+2 && mouseC <= c+4 {
				return
			} else if mouseR < r || mouseR >= r+h || mouseC < c || mouseC >= c+w {
				return
			} else if mouseR == r+2 && mouseC >= c+2 && mouseC < c+2+iw {
				focus = 0
			} else if mouseR == r+4 && mouseC >= c+2 && mouseC < c+2+16 {
				focus = 1
				mc = !mc
			} else if mouseR == btnY {
				for i, bx := range boxes {
					if mouseC >= bx.x0 && mouseC < bx.x1 {
						pressBtnAt(mouseR, mouseC)
						switch i {
						case 0:
							runSearch(true)
						case 1:
							runSearch(false)
						}
						return
					}
				}
			}
		case k == "enter":
			pressDefBtn()
			switch focus {
			case 3:
				runSearch(false)
			case 4:
				return
			default:
				runSearch(true)
			}
			return
		case focus == 0:
			editInputKey(&q, &p, k)
		case focus == 1 && k == " ":
			mc = !mc
		case focus >= 2 && k == "left":
			if focus > 2 {
				focus--
			}
		case focus >= 2 && k == "right":
			if focus < 4 {
				focus++
			}
		case focus >= 2 && k == " ":
			pressDefBtn()
			switch focus {
			case 3:
				runSearch(false)
			case 4:
				return
			default:
				runSearch(true)
			}
			return
		}
	}
}

func replaceDialog(v *editorWin) {
	if v == nil {
		return
	}
	q := Q
	if sel := selectedText(v); sel != "" && !strings.Contains(sel, "\n") {
		q = sel
	}
	rep := R
	pQ := runeLen(q)
	pR := runeLen(rep)
	mc := matchCase
	focus := 0 // 0: find, 1: replace, 2: match case, 3: Find Next, 4: Replace, 5: Replace All, 6: Cancel

	doFindNext := func() {
		if q == "" {
			return
		}
		Q = q
		R = rep
		matchCase = mc
		if !findNextInWin(v, q, mc) {
			say(fmt.Sprintf("Cannot find %q", q))
		}
	}
	doReplace := func() {
		if q == "" {
			return
		}
		Q = q
		R = rep
		matchCase = mc
		if !replaceCurrentInWin(v, q, rep, mc) {
			say(fmt.Sprintf("Cannot find %q", q))
		}
	}
	doReplaceAll := func() {
		if q == "" {
			return
		}
		Q = q
		R = rep
		matchCase = mc
		cnt := replaceAllInWin(v, q, rep, mc)
		say(fmt.Sprintf("Replaced %d occurrence(s)", cnt))
	}

	for {
		draw()
		hideCurs()
		th := curTheme()
		w := min(cols-2, 62)
		if w < 30 {
			w = max(20, cols-2)
		}
		h := min(rows-2, 13)
		r := max(1, (rows-h)/2)
		c := max(0, (cols-w)/2)
		panel(r, c, h, w, "Replace")

		iw := max(8, w-4)
		lbl1St := style(th.panelFill)
		if focus == 0 {
			lbl1St = style(th.hdrActive)
		}
		putText(r+1, c+2, runeSlice("Find what:", 0, w-4), lbl1St)
		drawInputField(r+2, c+2, iw, q, pQ, focus == 0)

		lbl2St := style(th.panelFill)
		if focus == 1 {
			lbl2St = style(th.hdrActive)
		}
		putText(r+3, c+2, runeSlice("Replace with:", 0, w-4), lbl2St)
		drawInputField(r+4, c+2, iw, rep, pR, focus == 1)

		mcChk := "[ ] Match case"
		if mc {
			mcChk = "[x] Match case"
		}
		mcSt := style(th.panelFill)
		if focus == 2 {
			mcSt = style(th.hdrActive)
		}
		putText(r+6, c+2, runeSlice(mcChk, 0, w-4), mcSt)

		btns := []string{"Find Next", "Replace", "Replace All", "Cancel"}
		gap := 2
		if w < 60 {
			gap = 1
		}
		bx := c + 2
		type btnBox struct{ x0, x1 int }
		boxes := make([]btnBox, len(btns))
		btnY := min(r+h-3, r+8)
		for i, lbl := range btns {
			isDef := (focus == i+3) || (focus < 3 && i == 0)
			bw := drawbtn(btnY, bx, lbl, isDef)
			boxes[i] = btnBox{bx, bx + bw}
			bx += bw + gap
		}

		putText(r+h-1, c+2, runeSlice("Tab:Next  Enter:Action  Esc:Cancel", 0, max(0, w-4)), style(th.panelHint))
		flush()

		k, ok := inkey(100)
		if !ok || k == "release" || k == "drag" {
			continue
		}
		switch {
		case k == "eof" || k == "esc":
			return
		case k == "tab":
			focus = (focus + 1) % 7
		case k == "shift-tab":
			focus = (focus + 6) % 7
		case k == "alt-c":
			mc = !mc
		case k == "click":
			if mouseR == r && mouseC >= c+2 && mouseC <= c+4 {
				return
			} else if mouseR < r || mouseR >= r+h || mouseC < c || mouseC >= c+w {
				return
			} else if mouseR == r+2 && mouseC >= c+2 && mouseC < c+2+iw {
				focus = 0
			} else if mouseR == r+4 && mouseC >= c+2 && mouseC < c+2+iw {
				focus = 1
			} else if mouseR == r+6 && mouseC >= c+2 && mouseC < c+2+16 {
				focus = 2
				mc = !mc
			} else if mouseR == btnY {
				for i, bx := range boxes {
					if mouseC >= bx.x0 && mouseC < bx.x1 {
						pressBtnAt(mouseR, mouseC)
						focus = i + 3
						switch i {
						case 0:
							doFindNext()
						case 1:
							doReplace()
						case 2:
							doReplaceAll()
						case 3:
							return
						}
						break
					}
				}
			}
		case k == "enter":
			pressDefBtn()
			switch focus {
			case 4:
				doReplace()
			case 5:
				doReplaceAll()
			case 6:
				return
			default:
				doFindNext()
			}
		case focus == 0:
			editInputKey(&q, &pQ, k)
		case focus == 1:
			editInputKey(&rep, &pR, k)
		case focus == 2 && k == " ":
			mc = !mc
		case focus >= 3 && k == "left":
			if focus > 3 {
				focus--
			}
		case focus >= 3 && k == "right":
			if focus < 6 {
				focus++
			}
		case focus >= 3 && k == " ":
			pressDefBtn()
			switch focus {
			case 4:
				doReplace()
			case 5:
				doReplaceAll()
			case 6:
				return
			default:
				doFindNext()
			}
		}
	}
}

// ynCancel returns 1 for Yes, 0 for No, -1 for Cancel/Esc.
func ynCancel(q string) int {
	focus := 0 // 0: Yes, 1: No, 2: Cancel
	for {
		draw()
		hideCurs()
		th := curTheme()
		w := min(cols-4, max(44, runeLen(q)+6))
		r := rows/2 - 3
		c := (cols - w) / 2
		panel(r, c, 7, w, "Confirm")
		putText(r+2, c+2, runeSlice(q, 0, w-4), style(th.panelFill))
		bx := c + w/2 - 16
		yw := drawbtn(r+4, bx, "Yes", focus == 0)
		nw := drawbtn(r+4, bx+10, "No", focus == 1)
		cw := drawbtn(r+4, bx+19, "Cancel", focus == 2)
		flush()
		k, ok := inkey(100)
		if !ok || k == "release" || k == "drag" {
			continue
		}
		switch k {
		case "y", "Y":
			pressBtnAt(r+4, bx)
			return 1
		case "n", "N":
			pressBtnAt(r+4, bx+10)
			return 0
		case "esc", "eof", "ctrl-c":
			return -1
		case "tab", "right":
			focus = (focus + 1) % 3
		case "shift-tab", "left":
			focus = (focus + 2) % 3
		case "enter", " ":
			pressDefBtn()
			switch focus {
			case 1:
				return 0
			case 2:
				return -1
			default:
				return 1
			}
		case "click":
			if mouseR == r && mouseC >= c+2 && mouseC <= c+4 {
				return -1
			} else if mouseR == r+4 && mouseC >= bx && mouseC < bx+yw {
				pressBtnAt(mouseR, mouseC)
				return 1
			} else if mouseR == r+4 && mouseC >= bx+10 && mouseC < bx+10+nw {
				pressBtnAt(mouseR, mouseC)
				return 0
			} else if mouseR == r+4 && mouseC >= bx+19 && mouseC < bx+19+cw {
				pressBtnAt(mouseR, mouseC)
				return -1
			} else if mouseR < r || mouseR >= r+7 || mouseC < c || mouseC >= c+w {
				return -1
			}
		}
	}
}

func yn(q string) bool {
	return ynCancel(q) == 1
}

// diskCheckMS is the minimum interval between external-modification checks.
var diskCheckMS int64 = 1000

// fileChangedDialog tells the user that v's file was modified on disk and
// returns true to discard local changes and reload, false to keep them.
func fileChangedDialog(v *editorWin) bool {
	focus := 1 // 0: Reload, 1: Keep (safe default)
	l1 := fmt.Sprintf("%s was modified on disk.", winTitle(v))
	l2 := "Reload it from disk?"
	if v.dirty {
		l2 = "Discard your changes and reload it from disk?"
	}
	for {
		draw()
		hideCurs()
		th := curTheme()
		w := min(cols-4, max(44, max(runeLen(l1), runeLen(l2))+6))
		r := rows/2 - 3
		c := (cols - w) / 2
		panel(r, c, 8, w, "File Changed")
		putText(r+2, c+2, runeSlice(l1, 0, w-4), style(th.panelFill))
		putText(r+3, c+2, runeSlice(l2, 0, w-4), style(th.panelFill))
		bx := c + w/2 - 10
		rw := drawbtn(r+5, bx, "Reload", focus == 0)
		kw := drawbtn(r+5, bx+12, "Keep", focus == 1)
		flush()
		k, ok := inkey(100)
		if !ok || k == "release" || k == "drag" {
			continue
		}
		switch k {
		case "r", "R":
			pressBtnAt(r+5, bx)
			return true
		case "k", "K":
			pressBtnAt(r+5, bx+12)
			return false
		case "esc", "eof", "ctrl-c":
			return false
		case "tab", "right", "shift-tab", "left":
			focus = 1 - focus
		case "enter", " ":
			pressDefBtn()
			return focus == 0
		case "click":
			if mouseR == r && mouseC >= c+2 && mouseC <= c+4 {
				return false
			} else if mouseR == r+5 && mouseC >= bx && mouseC < bx+rw {
				pressBtnAt(mouseR, mouseC)
				return true
			} else if mouseR == r+5 && mouseC >= bx+12 && mouseC < bx+12+kw {
				pressBtnAt(mouseR, mouseC)
				return false
			}
		}
	}
}

// checkDiskChanges prompts for every open window whose file was modified on
// disk since it was loaded or saved. Reload discards local changes; Keep
// retains the buffer (marking it modified, since it now differs from disk).
func checkDiskChanges() {
	for _, v := range append([]*editorWin(nil), W...) {
		if !diskChanged(v) {
			continue
		}
		focus(v)
		if fileChangedDialog(v) {
			reloadFromDisk(v)
		} else {
			v.disk = statDisk(v.filename)
			v.dirty = true
		}
		DIRTY = true
	}
}

func pick(ttl string, items []string, sel int) int {
	top := 0
	n := len(items)
	if n == 0 {
		return -1
	}
	for {
		draw()
		hideCurs()
		th := curTheme()
		lw := runeLen(ttl) + 10
		for _, t := range items {
			lw = max(lw, runeLen(t)+6)
		}
		w := min(cols-4, lw+2)
		vh := min(n, max(3, rows-8))
		r := (rows - vh - 2) / 2
		c := (cols - w) / 2
		if sel < top {
			top = sel
		}
		if sel >= top+vh {
			top = sel - vh + 1
		}
		panel(r, c, vh+2, w, ttl)
		itemSt := style(th.listItem)
		selSt := style(th.listSel)
		for i := 0; i < vh; i++ {
			st := itemSt
			if top+i == sel {
				st = selSt
			}
			putText(r+1+i, c+1, runePad(" "+items[top+i], w-2), st)
		}
		flush()
		k, ok := inkey(100)
		if !ok || k == "release" || k == "drag" {
			continue
		}
		switch {
		case k == "eof":
			return -1
		case k == "enter":
			return sel
		case k == "esc":
			return -1
		case k == "up" || k == "wheelup":
			sel = max(0, sel-1)
		case k == "down" || k == "wheeldown":
			sel = min(n-1, sel+1)
		case k == "pgup":
			sel = max(0, sel-vh)
		case k == "pgdn":
			sel = min(n-1, sel+vh)
		case k == "home":
			sel = 0
		case k == "end":
			sel = n - 1
		case k == "click":
			if mouseR == r && mouseC >= c+2 && mouseC <= c+4 {
				return -1
			} else if mouseR > r && mouseR <= r+vh && mouseC > c && mouseC < c+w-1 {
				return top + mouseR - r - 1
			} else if mouseR < r || mouseR >= r+vh+2 || mouseC < c || mouseC >= c+w {
				return -1
			}
		case runeLen(k) == 1:
			for i, t := range items {
				if strings.EqualFold(runeAt(t, 0), k) {
					sel = i
					break
				}
			}
		}
	}
}

func note(ttl string, lines []string) {
	noteDialog(ttl, lines, true)
}

// noteDialog shows a scrollable text dialog; showHint controls the bottom
// "Esc or any key closes" line (it is always shown when the text scrolls).
func noteDialog(ttl string, lines []string, showHint bool) {
	top := 0
	n := len(lines)
	for {
		draw()
		hideCurs()
		th := curTheme()
		lw := runeLen(ttl) + 10
		for _, t := range lines {
			lw = max(lw, runeLen(t)+4)
		}
		w := min(cols-4, lw)
		vh := min(n, max(3, rows-7))
		hasHint := showHint || n > vh
		ph := vh + 2
		if hasHint {
			ph = vh + 3
		}
		r := (rows - ph) / 2
		c := (cols - w) / 2
		panel(r, c, ph, w, ttl)
		bodySt := style(th.panelFill)
		for i := 0; i < vh; i++ {
			putText(r+1+i, c+1, runePad(lines[top+i], w-2), bodySt)
		}
		if hasHint {
			hint := "Esc or any key closes"
			if n > vh {
				hint = "Up/Down scroll, " + hint
			}
			putText(r+vh+1, c+2, runePad(hint, max(0, w-4)), style(th.panelHint))
		}
		flush()
		k, ok := inkey(100)
		if !ok || k == "release" || k == "drag" {
			continue
		}
		switch k {
		case "up", "wheelup":
			top = max(0, top-1)
		case "down", "wheeldown":
			top = max(0, min(n-vh, top+1))
		case "pgup":
			top = max(0, top-vh)
		case "pgdn":
			top = max(0, min(n-vh, top+vh))
		default:
			return
		}
	}
}

type folderNode struct {
	label     string
	path      string
	isCurrent bool
	isSep     bool
}

type dirEntry struct {
	name    string
	label   string
	path    string
	isDir   bool
	sizeStr string
}

func formatFileSize(sz int64) string {
	switch {
	case sz < 1024:
		return fmt.Sprintf("%d B", sz)
	case sz < 1024*1024:
		return fmt.Sprintf("%.1f K", float64(sz)/1024)
	case sz < 1024*1024*1024:
		return fmt.Sprintf("%.1f M", float64(sz)/(1024*1024))
	default:
		return fmt.Sprintf("%.1f G", float64(sz)/(1024*1024*1024))
	}
}

func buildFolderTree(curDir string) ([]folderNode, int) {
	var nodes []folderNode
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		nodes = append(nodes, folderNode{label: "~ Home", path: home})
		for _, sub := range []string{"Desktop", "Documents", "Downloads"} {
			sp := filepath.Join(home, sub)
			if st, e := os.Stat(sp); e == nil && st.IsDir() {
				nodes = append(nodes, folderNode{label: "  " + sub, path: sp})
			}
		}
		nodes = append(nodes, folderNode{isSep: true})
	}

	var chain []string
	p := curDir
	for {
		chain = append(chain, p)
		parent := filepath.Dir(p)
		if parent == p {
			break
		}
		p = parent
	}
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}

	curIdx := len(nodes)
	for depth, ap := range chain {
		indent := strings.Repeat(" ", min(depth, 4))
		nm := filepath.Base(ap)
		if ap == filepath.Dir(ap) {
			nm = ap
		}
		isCur := ap == curDir
		icon := "▸ "
		if isCur {
			icon = "▾ "
			curIdx = len(nodes)
		}
		nodes = append(nodes, folderNode{
			label:     indent + icon + nm,
			path:      ap,
			isCurrent: isCur,
		})
	}

	if ents, err := os.ReadDir(curDir); err == nil {
		var subdirs []string
		for _, e := range ents {
			isDir := e.IsDir()
			if !isDir && e.Type()&os.ModeSymlink != 0 {
				if st, e2 := os.Stat(filepath.Join(curDir, e.Name())); e2 == nil {
					isDir = st.IsDir()
				}
			}
			if isDir {
				subdirs = append(subdirs, e.Name())
			}
		}
		sort.Slice(subdirs, func(i, j int) bool {
			return strings.ToLower(subdirs[i]) < strings.ToLower(subdirs[j])
		})
		childIndent := strings.Repeat(" ", min(len(chain), 4)+1)
		for _, sd := range subdirs {
			nodes = append(nodes, folderNode{
				label: childIndent + "▸ " + sd,
				path:  filepath.Join(curDir, sd),
			})
		}
	}
	return nodes, curIdx
}

func readDirEntries(dir string) ([]dirEntry, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var list []dirEntry
	parent := filepath.Dir(dir)
	if parent != dir {
		list = append(list, dirEntry{
			name:    "..",
			label:   "../",
			path:    parent,
			isDir:   true,
			sizeStr: "<UP>",
		})
	}
	var dirs, files []dirEntry
	for _, e := range ents {
		nm := e.Name()
		full := filepath.Join(dir, nm)
		isDir := e.IsDir()
		var sz int64
		if info, e2 := e.Info(); e2 == nil {
			sz = info.Size()
		}
		if e.Type()&os.ModeSymlink != 0 {
			if st, e2 := os.Stat(full); e2 == nil {
				isDir = st.IsDir()
				sz = st.Size()
			}
		}
		if isDir {
			dirs = append(dirs, dirEntry{
				name:    nm,
				label:   "▸ " + nm + "/",
				path:    full,
				isDir:   true,
				sizeStr: "<DIR>",
			})
		} else {
			files = append(files, dirEntry{
				name:    nm,
				label:   "  " + nm,
				path:    full,
				isDir:   false,
				sizeStr: formatFileSize(sz),
			})
		}
	}
	sort.Slice(dirs, func(i, j int) bool { return strings.ToLower(dirs[i].name) < strings.ToLower(dirs[j].name) })
	sort.Slice(files, func(i, j int) bool { return strings.ToLower(files[i].name) < strings.ToLower(files[j].name) })
	list = append(list, dirs...)
	list = append(list, files...)
	return list, nil
}

func expandUserPath(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, "~\\") {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			if len(p) == 1 {
				return home
			}
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

func openFileDialog() {
	curDir, err := os.Getwd()
	if err != nil {
		curDir = "."
	}
	if abs, e := filepath.Abs(curDir); e == nil {
		curDir = abs
	}

	pane := 2 // 0: folders, 1: directory, 2: filename input, 3: buttons
	leftIdx, leftTop := 0, 0
	rightIdx, rightTop := 0, 0
	btnIdx := 0
	fileInput := ""
	p := 0
	lastClickIdx := -1
	var lastClickAt int64

	var folders []folderNode
	var entries []dirEntry

	loadDir := func(dir string) bool {
		if abs, e := filepath.Abs(dir); e == nil {
			dir = abs
		}
		ents, e := readDirEntries(dir)
		if e != nil {
			say(fmt.Sprintf("Cannot read %s: %v", dir, e))
			return false
		}
		curDir = dir
		entries = ents
		var curNode int
		folders, curNode = buildFolderTree(curDir)
		leftIdx = curNode
		leftTop = max(0, leftIdx-2)
		rightIdx = 0
		rightTop = 0
		lastClickIdx = -1
		return true
	}

	if !loadDir(curDir) {
		return
	}

	moveLeftIdx := func(delta int) {
		if len(folders) == 0 {
			return
		}
		idx := leftIdx
		for {
			idx += delta
			if idx < 0 || idx >= len(folders) {
				return
			}
			if !folders[idx].isSep {
				leftIdx = idx
				return
			}
		}
	}

	syncInputFromRight := func() {
		if rightIdx >= 0 && rightIdx < len(entries) && !entries[rightIdx].isDir {
			fileInput = entries[rightIdx].name
			p = runeLen(fileInput)
		}
	}

	openResolvedInput := func() bool {
		raw := strings.TrimSpace(fileInput)
		if raw == "" {
			if rightIdx >= 0 && rightIdx < len(entries) {
				ch := entries[rightIdx]
				if ch.isDir {
					loadDir(ch.path)
					return false
				}
				openWin(ch.path)
				return true
			}
			return false
		}
		expanded := expandUserPath(raw)
		target := expanded
		if !filepath.IsAbs(target) {
			target = filepath.Join(curDir, target)
		}
		target = filepath.Clean(target)
		if info, err := os.Stat(target); err == nil && info.IsDir() {
			if loadDir(target) {
				fileInput = ""
				p = 0
			}
			return false
		}
		openWin(target)
		return true
	}

	for {
		draw()
		hideCurs()
		th := curTheme()

		w := max(42, min(cols-2, 78))
		h := max(13, min(rows-2, 22))
		r := max(1, (rows-h)/2)
		c := max(1, (cols-w)/2)
		panel(r, c, h, w, "Open File")

		// Row r+1: Up button + current directory path bar
		putText(r+1, c+2, "[↑]", style(th.hdrActive))
		addrC := c + 6
		addrW := max(10, c+w-2-addrC)
		addrTxt := curDir
		if runeLen(addrTxt) > addrW {
			addrTxt = "…" + runeSlice(addrTxt, runeLen(addrTxt)-(addrW-1))
		}
		putText(r+1, addrC, runePad(addrTxt, addrW), style(th.input))

		// Pane layout
		leftW := max(14, min(25, (w-5)/3))
		sepC := c + 2 + leftW
		rightC := sepC + 1
		rightW := max(14, c+w-2-rightC)
		sepRow := r + h - 6
		listStart := r + 3
		listH := max(2, sepRow-listStart)

		// Row r+2: Column headers
		hdrLSt := style(th.hdr)
		if pane == 0 {
			hdrLSt = style(th.hdrActive)
		}
		hdrRSt := style(th.hdr)
		if pane == 1 {
			hdrRSt = style(th.hdrActive)
		}
		putText(r+2, c+2, runePad("Folders", leftW), hdrLSt)
		putText(r+2, sepC, "│", style(th.panelFill))
		if rightW >= 24 {
			nameHeader := runePad(" Name", rightW-7) + runePad("Size ", -7)
			putText(r+2, rightC, runeSlice(nameHeader, 0, rightW), hdrRSt)
		} else {
			putText(r+2, rightC, runePad(" Name", rightW), hdrRSt)
		}

		// Left pane: Folder navigation tree
		if leftIdx < leftTop {
			leftTop = leftIdx
		}
		if leftIdx >= leftTop+listH {
			leftTop = leftIdx - listH + 1
		}
		itemSt := style(th.listItem)
		selSt := style(th.listSel)
		selBlurSt := style(th.listSelBlur)
		curFolderSt := style(th.input)
		sepSt := style(th.panelHint)
		panelSt := style(th.panelFill)

		for i := 0; i < listH; i++ {
			row := listStart + i
			putText(row, sepC, "│", panelSt)
			idx := leftTop + i
			if idx >= len(folders) {
				putText(row, c+2, strings.Repeat(" ", leftW), itemSt)
				continue
			}
			f := folders[idx]
			if f.isSep {
				putText(row, c+2, strings.Repeat("─", leftW), sepSt)
				continue
			}
			st := itemSt
			if f.isCurrent {
				st = curFolderSt
			}
			if idx == leftIdx {
				if pane == 0 {
					st = selSt
				} else {
					st = selBlurSt
				}
			}
			putText(row, c+2, runePad(runeSlice(f.label, 0, leftW), leftW), st)
		}

		// Right pane: Directory contents
		if rightIdx < rightTop {
			rightTop = rightIdx
		}
		if rightIdx >= rightTop+listH {
			rightTop = rightIdx - listH + 1
		}
		for i := 0; i < listH; i++ {
			row := listStart + i
			idx := rightTop + i
			if len(entries) == 0 && i == 0 {
				putText(row, rightC, runePad(" (empty folder)", rightW), itemSt)
				continue
			}
			if idx >= len(entries) {
				putText(row, rightC, strings.Repeat(" ", rightW), itemSt)
				continue
			}
			ent := entries[idx]
			st := itemSt
			if idx == rightIdx {
				if pane == 1 {
					st = selSt
				} else {
					st = selBlurSt
				}
			}
			var lineTxt string
			if rightW >= 24 {
				nameW := rightW - 8
				lineTxt = runePad(runeSlice(ent.label, 0, nameW), nameW) + " " + runePad(ent.sizeStr, -6) + " "
			} else {
				lineTxt = runePad(runeSlice(ent.label, 0, rightW), rightW)
			}
			putText(row, rightC, runeSlice(lineTxt, 0, rightW), st)
		}

		// Horizontal divider
		putText(sepRow, c+1, strings.Repeat("─", leftW+1)+"┴"+strings.Repeat("─", max(0, rightW+1)), panelSt)

		// Filename input row
		fnRow := r + h - 5
		fnLblSt := panelSt
		if pane == 2 {
			fnLblSt = style(th.hdrActive)
		}
		putText(fnRow, c+2, "File name:", fnLblSt)
		inC := c + 13
		inW := max(8, c+w-2-inC)
		if p > runeLen(fileInput) {
			p = runeLen(fileInput)
		}
		drawInputField(fnRow, inC, inW, fileInput, p, pane == 2)

		// Action buttons row
		btnY := r + h - 3
		openC := c + w - 23
		cancC := c + w - 13
		openW := drawbtn(btnY, openC, "Open", pane != 3 || btnIdx == 0)
		cancW := drawbtn(btnY, cancC, "Cancel", pane == 3 && btnIdx == 1)

		// Footer hint
		putText(r+h-1, c+2, runeSlice("Tab:Pane ↑↓:Browse Enter:Open Esc:Cancel", 0, w-4), style(th.panelHint))
		flush()

		k, ok := inkey(100)
		if !ok || k == "release" || k == "drag" {
			continue
		}
		switch {
		case k == "eof" || k == "esc":
			return
		case k == "tab":
			switch pane {
			case 0:
				pane = 1
			case 1:
				pane = 2
			case 2:
				pane = 3
				btnIdx = 0
			case 3:
				if btnIdx == 0 {
					btnIdx = 1
				} else {
					pane = 0
				}
			}
		case k == "shift-tab":
			switch pane {
			case 0:
				pane = 3
				btnIdx = 1
			case 1:
				pane = 0
			case 2:
				pane = 1
			case 3:
				if btnIdx == 1 {
					btnIdx = 0
				} else {
					pane = 2
				}
			}
		case k == "up" || k == "wheelup":
			if k == "wheelup" && mouseC >= c+2 && mouseC < sepC {
				moveLeftIdx(-1)
			} else if k == "wheelup" && mouseC >= rightC && mouseC < rightC+rightW {
				rightIdx = max(0, rightIdx-1)
			} else if pane == 0 {
				moveLeftIdx(-1)
			} else if pane == 1 {
				rightIdx = max(0, rightIdx-1)
				syncInputFromRight()
			} else if pane == 2 {
				pane = 1
			} else if pane == 3 {
				pane = 2
			}
		case k == "down" || k == "wheeldown":
			if k == "wheeldown" && mouseC >= c+2 && mouseC < sepC {
				moveLeftIdx(1)
			} else if k == "wheeldown" && mouseC >= rightC && mouseC < rightC+rightW {
				if len(entries) > 0 {
					rightIdx = min(len(entries)-1, rightIdx+1)
				}
			} else if pane == 0 {
				moveLeftIdx(1)
			} else if pane == 1 {
				if len(entries) > 0 {
					rightIdx = min(len(entries)-1, rightIdx+1)
					syncInputFromRight()
				}
			} else if pane == 2 {
				pane = 3
				btnIdx = 0
			}
		case k == "pgup":
			if pane == 0 {
				for i := 0; i < listH; i++ {
					moveLeftIdx(-1)
				}
			} else if pane == 1 {
				rightIdx = max(0, rightIdx-listH)
				syncInputFromRight()
			}
		case k == "pgdn":
			if pane == 0 {
				for i := 0; i < listH; i++ {
					moveLeftIdx(1)
				}
			} else if pane == 1 && len(entries) > 0 {
				rightIdx = min(len(entries)-1, rightIdx+listH)
				syncInputFromRight()
			}
		case k == "left":
			switch pane {
			case 1:
				pane = 0
			case 2:
				p = max(0, p-1)
			case 3:
				btnIdx = (btnIdx + 1) % 2
			}
		case k == "right":
			switch pane {
			case 0:
				pane = 1
			case 2:
				p = min(runeLen(fileInput), p+1)
			case 3:
				btnIdx = (btnIdx + 1) % 2
			}
		case k == "home" || k == "ctrl-a":
			if pane == 0 {
				leftIdx = 0
				if len(folders) > 0 && folders[0].isSep {
					moveLeftIdx(1)
				}
			} else if pane == 1 {
				rightIdx = 0
				syncInputFromRight()
			} else if pane == 2 {
				p = 0
			}
		case k == "end" || k == "ctrl-e":
			if pane == 0 && len(folders) > 0 {
				leftIdx = len(folders) - 1
			} else if pane == 1 && len(entries) > 0 {
				rightIdx = len(entries) - 1
				syncInputFromRight()
			} else if pane == 2 {
				p = runeLen(fileInput)
			}
		case k == "bs":
			if pane == 2 && p > 0 {
				fileInput = runeSlice(fileInput, 0, p-1) + runeSlice(fileInput, p)
				p--
			} else if pane == 1 {
				parent := filepath.Dir(curDir)
				if parent != curDir {
					loadDir(parent)
				}
			}
		case k == "del":
			if pane == 2 {
				fileInput = runeSlice(fileInput, 0, p) + runeSlice(fileInput, p+1)
			}
		case k == "ctrl-u":
			if pane == 2 {
				fileInput = ""
				p = 0
			}
		case k == "enter" || (pane == 3 && k == " "):
			switch pane {
			case 0:
				if leftIdx >= 0 && leftIdx < len(folders) && !folders[leftIdx].isSep {
					loadDir(folders[leftIdx].path)
				}
			case 1:
				if rightIdx >= 0 && rightIdx < len(entries) {
					ch := entries[rightIdx]
					if ch.isDir {
						loadDir(ch.path)
					} else {
						openWin(ch.path)
						return
					}
				}
			case 2:
				pressDefBtn()
				if openResolvedInput() {
					return
				}
			case 3:
				pressDefBtn()
				if btnIdx == 1 {
					return
				}
				if openResolvedInput() {
					return
				}
			}
		case k == "click":
			if mouseR == r && mouseC >= c+2 && mouseC <= c+4 {
				return
			}
			if mouseR < r || mouseR >= r+h || mouseC < c || mouseC >= c+w {
				return
			}
			if mouseR == r+1 && mouseC >= c+2 && mouseC < c+5 {
				parent := filepath.Dir(curDir)
				if parent != curDir {
					loadDir(parent)
				}
				continue
			}
			if mouseR >= listStart && mouseR < listStart+listH {
				if mouseC >= c+2 && mouseC < sepC {
					pane = 0
					idx := leftTop + (mouseR - listStart)
					if idx >= 0 && idx < len(folders) && !folders[idx].isSep {
						leftIdx = idx
						loadDir(folders[idx].path)
					}
					continue
				}
				if mouseC >= rightC && mouseC < rightC+rightW {
					pane = 1
					idx := rightTop + (mouseR - listStart)
					if idx >= 0 && idx < len(entries) {
						now := nowMS()
						if idx == lastClickIdx && now-lastClickAt < 600 {
							ch := entries[idx]
							if ch.isDir {
								loadDir(ch.path)
							} else {
								openWin(ch.path)
								return
							}
						} else {
							rightIdx = idx
							lastClickIdx = idx
							lastClickAt = now
							syncInputFromRight()
						}
					}
					continue
				}
			}
			if mouseR == fnRow && mouseC >= inC && mouseC < inC+inW {
				pane = 2
				vo := max(0, p-(inW-2))
				p = min(runeLen(fileInput), vo+(mouseC-inC))
				continue
			}
			if mouseR == btnY {
				if mouseC >= openC && mouseC < openC+openW {
					pressBtnAt(mouseR, mouseC)
					if openResolvedInput() {
						return
					}
				} else if mouseC >= cancC && mouseC < cancC+cancW {
					pressBtnAt(mouseR, mouseC)
					return
				}
				continue
			}
		case runeLen(k) == 1:
			if pane == 2 {
				fileInput = runeSlice(fileInput, 0, p) + k + runeSlice(fileInput, p)
				p++
			} else if pane == 1 {
				for i, ent := range entries {
					if strings.EqualFold(runeAt(ent.name, 0), k) {
						rightIdx = i
						syncInputFromRight()
						break
					}
				}
			} else if pane == 0 {
				for i, f := range folders {
					if !f.isSep && strings.EqualFold(runeAt(strings.TrimLeft(f.label, " ▸▾~"), 0), k) {
						leftIdx = i
						break
					}
				}
			}
		}
	}
}

func configDialog() {
	work := cloneConfig(cfg)
	if work == nil {
		work = loadBaseConfig()
	}
	base := loadBaseConfig()
	previewDarkMode = &work.DarkMode
	defer func() {
		previewDarkMode = nil
	}()

	pane := 1 // 0: extensions, 1: token roles, 2: buttons
	extIdx := 0
	extTop := 0
	roleIdx := 0
	btnIdx := 0

	// Try to pre-select the active window's extension if any
	buildTargets := func() []string {
		t := []string{"Default"}
		t = append(t, sortedExtensions(work)...)
		return t
	}
	targets := buildTargets()
	if aw := activeWin(); aw != nil {
		if m := matchExtension(aw.filename, work); m != "" {
			for i, t := range targets {
				if t == m {
					extIdx = i
					break
				}
			}
		}
	}

	getEffective := func(tgt string) (ColorScheme, string) {
		if tgt == "Default" {
			return work.DefaultColors, "default"
		}
		ec := work.Extensions[tgt]
		return work.DefaultColors.merge(ec.Colors), ec.Language
	}

	getRaw := func(tgt string, role TokenRole) string {
		if tgt == "Default" {
			return work.DefaultColors.get(role)
		}
		return work.Extensions[tgt].Colors.get(role)
	}

	setColor := func(tgt string, role TokenRole, val string) {
		if tgt == "Default" {
			work.DefaultColors = work.DefaultColors.with(role, val)
			return
		}
		ec := work.Extensions[tgt]
		ec.Colors = ec.Colors.with(role, val)
		work.Extensions[tgt] = ec
	}

	cycleRoleColor := func(tgt string, role TokenRole, dir int) {
		eff, _ := getEffective(tgt)
		cur := eff.get(role)
		pal := fgPalette
		if role == RoleBackground {
			pal = bgPalette
		}
		next := cycleColor(cur, pal, dir)
		setColor(tgt, role, next)
	}

	addExtension := func() {
		extIn, ok := ask("Add Extension", "File extension (e.g. .mjs or .py3):", "")
		if !ok {
			return
		}
		ext := normalizeExt(extIn)
		if ext == "" {
			return
		}
		langs := []string{"python", "bash", "c", "cpp", "go", "rust", "typescript", "javascript"}
		li := pick("Language for "+ext, langs, 0)
		if li < 0 {
			return
		}
		ec := work.Extensions[ext]
		ec.Language = langs[li]
		work.Extensions[ext] = ec
		targets = buildTargets()
		for i, t := range targets {
			if t == ext {
				extIdx = i
				break
			}
		}
	}

	runButton := func(idx int, tgt string) bool {
		switch idx {
		case 0: // Save
			cfg = work
			for _, w := range W {
				w.hlValid = 0
			}
			if err := saveConfig(cfg); err != nil {
				say(fmt.Sprintf("Error saving %s: %v", configPath(), err))
			} else {
				say("Saved configuration to " + configPath())
			}
			return true
		case 1: // + Ext
			addExtension()
		case 2: // Reset Ext
			if tgt == "Default" {
				work.DefaultColors = base.DefaultColors
				if !work.DarkMode {
					setDarkMode(work, false)
				}
			} else if bExt, ok := base.Extensions[tgt]; ok {
				work.Extensions[tgt] = bExt
			} else {
				ec := work.Extensions[tgt]
				ec.Colors = ColorScheme{}
				work.Extensions[tgt] = ec
			}
		case 3: // Reset All
			work = cloneConfig(base)
			targets = buildTargets()
			extIdx = 0
		case 4: // Cancel
			return true
		}
		return false
	}

	for {
		targets = buildTargets()
		if extIdx >= len(targets) {
			extIdx = max(0, len(targets)-1)
		}
		tgt := targets[extIdx]
		eff, lang := getEffective(tgt)

		draw()
		hideCurs()
		th := curTheme()

		w := min(cols-2, 76)
		h := min(rows-2, 22)
		r := max(1, (rows-h)/2)
		c := max(1, (cols-w)/2)
		panel(r, c, h, w, "Syntax Colors (~/.nanoy)")

		// Row r+1: global toggles + active target badge
		darkChk := "[ ]"
		if work.DarkMode {
			darkChk = "[x]"
		}
		synChk := "[ ]"
		if work.SyntaxEnabled {
			synChk = "[x]"
		}
		lnChk := "[ ]"
		if work.LineNumbers {
			lnChk = "[x]"
		}
		topLine := fmt.Sprintf("%s Dark  %s Syntax  %s Lines  Tab:%d  Target: %s (%s)", darkChk, synChk, lnChk, work.TabSize, tgt, lang)
		putText(r+1, c+2, runeSlice(runePad(topLine, w-4), 0, w-4), style(th.panelFill))

		// Divider below top line
		leftW := 16
		rightC := c + 2 + leftW + 1
		rightW := max(20, c+w-2-rightC)

		// Left pane: Extension targets list
		listH := max(5, h-6)
		if extIdx < extTop {
			extTop = extIdx
		}
		if extIdx >= extTop+listH {
			extTop = extIdx - listH + 1
		}
		hdrL := "Extensions"
		hdrLSt := style(th.hdr)
		if pane == 0 {
			hdrLSt = style(th.hdrActive)
		}
		putText(r+2, c+2, runePad(hdrL, leftW), hdrLSt)
		itemSt := style(th.listItem)
		selSt := style(th.listSel)
		selBlurSt := style(th.listSelBlur)
		for i := 0; i < listH; i++ {
			idx := extTop + i
			st := itemSt
			if idx == extIdx {
				if pane == 0 {
					st = selSt
				} else {
					st = selBlurSt
				}
			}
			lbl := ""
			if idx < len(targets) {
				lbl = targets[idx]
			}
			putText(r+3+i, c+2, runePad(" "+lbl, leftW), st)
		}

		// Right pane top: Token roles (show up to 10 roles, scrollable if tight)
		hdrR := "Token Color  (←/→ change, B bold)"
		hdrRSt := style(th.hdr)
		if pane == 1 {
			hdrRSt = style(th.hdrActive)
		}
		putText(r+2, rightC, runeSlice(runePad(hdrR, rightW), 0, rightW), hdrRSt)

		roleVis := min(len(roleOrder), max(4, listH-4))
		roleTop := 0
		if roleIdx >= roleTop+roleVis {
			roleTop = roleIdx - roleVis + 1
		}
		panelSt := style(th.panelFill)
		for i := 0; i < roleVis; i++ {
			ri := roleTop + i
			role := roleOrder[ri]
			val := eff.get(role)
			raw := getRaw(tgt, role)
			ovr := "def"
			if tgt == "Default" || raw != "" {
				ovr = " * "
			}
			rowSt := panelSt
			if ri == roleIdx {
				if pane == 1 {
					rowSt = selSt
				} else {
					rowSt = selBlurSt
				}
			}
			lbl := runePad(roleLabels[role], 13)
			colDisp := runePad("< "+val+" >", 18)
			lineTxt := fmt.Sprintf(" %s %s %s", lbl, colDisp, ovr)
			putText(r+3+i, rightC, runeSlice(runePad(lineTxt, max(0, rightW-9)), 0, max(0, rightW-9)), rowSt)
			// Live color swatch on right edge
			var swSt uint32
			if role == RoleBackground {
				swSt = composeStyle(eff.Normal, val)
			} else {
				swSt = composeStyle(val, eff.Background)
			}
			swText := runePad(" Sample ", min(9, rightW))
			if rightW >= 10 {
				putText(r+3+i, rightC+rightW-len(swText), swText, swSt)
			}
		}

		// Right pane bottom: Live code preview
		prevR := r + 3 + roleVis + 1
		prevH := max(0, (r+h-3)-prevR)
		if prevH > 0 {
			putText(prevR-1, rightC, runeSlice(runePad("Preview ("+lang+"):", rightW), 0, rightW), style(th.hdr))
			snip := sampleSnippet(lang)
			bg := eff.Background
			normSt := composeStyle(eff.Normal, bg)
			fillRect(prevR, rightC, prevH, rightW, normSt)
			var st hlState
			for i := 0; i < prevH && i < len(snip); i++ {
				roles, outSt := highlightLine(lang, snip[i], st)
				st = outSt
				rs := []rune(snip[i])
				for j := 0; j < len(rs) && j < rightW; j++ {
					rl := RoleNormal
					if j < len(roles) {
						rl = roles[j]
					}
					fg := eff.get(rl)
					if fg == "" {
						fg = eff.Normal
					}
					back[(prevR+i)*cols+rightC+j] = cell{rs[j], composeStyle(fg, bg)}
				}
			}
		}

		// Buttons row
		btnY := r + h - 3
		btns := []string{"Save", "+ Ext", "Reset Ext", "Reset All", "Cancel"}
		bx := c + 2
		type btnBox struct{ x0, x1 int }
		btnBoxes := make([]btnBox, len(btns))
		for i, lbl := range btns {
			bw := drawbtn(btnY, bx, lbl, pane == 2 && btnIdx == i)
			btnBoxes[i] = btnBox{bx, bx + bw}
			bx += bw + 2
		}

		// Footer hint
		hint := "Tab:Pane ↑↓:Item ←→:Color D:Dark B:Bold A:+Ext Enter:Save Esc:Cancel"
		putText(r+h-1, c+2, runeSlice(hint, 0, w-4), style(th.panelHint))

		flush()
		k, ok := inkey(100)
		if !ok || k == "release" || k == "drag" {
			continue
		}
		switch k {
		case "eof", "esc":
			return
		case "tab":
			switch pane {
			case 0:
				pane = 1
			case 1:
				pane = 2
				btnIdx = 0
			case 2:
				if btnIdx < len(btns)-1 {
					btnIdx++
				} else {
					pane = 0
				}
			}
		case "shift-tab":
			switch pane {
			case 0:
				pane = 2
				btnIdx = len(btns) - 1
			case 1:
				pane = 0
			case 2:
				if btnIdx > 0 {
					btnIdx--
				} else {
					pane = 1
				}
			}
		case "up", "wheelup":
			if pane == 0 {
				extIdx = max(0, extIdx-1)
			} else if pane == 1 {
				roleIdx = max(0, roleIdx-1)
			}
		case "down", "wheeldown":
			if pane == 0 {
				extIdx = min(len(targets)-1, extIdx+1)
			} else if pane == 1 {
				roleIdx = min(len(roleOrder)-1, roleIdx+1)
			}
		case "left":
			if pane == 1 {
				cycleRoleColor(tgt, roleOrder[roleIdx], -1)
			} else if pane == 2 {
				btnIdx = (btnIdx + len(btns) - 1) % len(btns)
			}
		case "right":
			if pane == 1 {
				cycleRoleColor(tgt, roleOrder[roleIdx], 1)
			} else if pane == 2 {
				btnIdx = (btnIdx + 1) % len(btns)
			}
		case "b", "B":
			role := roleOrder[roleIdx]
			if role != RoleBackground {
				setColor(tgt, role, toggleBold(eff.get(role)))
			}
		case "a", "A":
			addExtension()
		case "d", "D":
			setDarkMode(work, !work.DarkMode)
		case "s", "S":
			work.SyntaxEnabled = !work.SyntaxEnabled
		case "l", "L":
			work.LineNumbers = !work.LineNumbers
		case " ":
			if pane == 1 {
				cycleRoleColor(tgt, roleOrder[roleIdx], 1)
				break
			}
			if pane != 2 {
				break
			}
			fallthrough
		case "enter":
			if pane == 2 {
				pressBtnAt(btnY, btnBoxes[btnIdx].x0)
				if runButton(btnIdx, tgt) {
					return
				}
			} else {
				pressBtnAt(btnY, btnBoxes[0].x0)
				if runButton(0, tgt) {
					return
				}
			}
		case "click":
			if mouseR == r && mouseC >= c+2 && mouseC <= c+4 {
				return
			}
			if mouseR == r+1 {
				if mouseC >= c+2 && mouseC < c+11 {
					setDarkMode(work, !work.DarkMode)
				} else if mouseC >= c+11 && mouseC < c+23 {
					work.SyntaxEnabled = !work.SyntaxEnabled
				} else if mouseC >= c+23 && mouseC < c+34 {
					work.LineNumbers = !work.LineNumbers
				}
				continue
			}
			// Left extension list
			if mouseC >= c+2 && mouseC < c+2+leftW && mouseR >= r+3 && mouseR < r+3+listH {
				pane = 0
				idx := extTop + (mouseR - (r + 3))
				if idx >= 0 && idx < len(targets) {
					extIdx = idx
				}
				continue
			}
			// Right token list
			if mouseC >= rightC && mouseC < rightC+rightW && mouseR >= r+3 && mouseR < r+3+roleVis {
				pane = 1
				ri := roleTop + (mouseR - (r + 3))
				if ri >= 0 && ri < len(roleOrder) {
					roleIdx = ri
					if mouseC >= rightC+15 && mouseC <= rightC+17 {
						cycleRoleColor(tgt, roleOrder[roleIdx], -1)
					} else if mouseC >= rightC+30 {
						cycleRoleColor(tgt, roleOrder[roleIdx], 1)
					}
				}
				continue
			}
			// Buttons
			if mouseR == btnY {
				pane = 2
				for i, bb := range btnBoxes {
					if mouseC >= bb.x0 && mouseC < bb.x1 {
						btnIdx = i
						pressBtnAt(mouseR, mouseC)
						if runButton(i, tgt) {
							return
						}
						break
					}
				}
				continue
			}
			if mouseR < r || mouseR >= r+h || mouseC < c || mouseC >= c+w {
				return
			}
		}
	}
}

func kmove() {
	v := activeWin()
	if v == nil {
		return
	}
	KMV = v.n
	for {
		hh := max(5, rows-3)
		MSG = "MOVE/SIZE: arrows move, Shift+arrows or HJKL resize, Enter done"
		MT = nowMS() + 1000
		draw()
		hideCurs()
		flush()
		k, ok := inkey(100)
		if !ok {
			continue
		}
		if k == "eof" {
			break
		}
		switch k {
		case "up", "k":
			v.r = max(1, v.r-1)
			v.zm = false
		case "down", "j":
			v.r = min(1+hh-v.h, v.r+1)
			v.zm = false
		case "left", "h":
			v.c = max(0, v.c-1)
			v.zm = false
		case "right", "l":
			v.c = min(cols-v.w, v.c+1)
			v.zm = false
		case "shift-up", "alt-up", "K", "-":
			v.h = max(5, v.h-1)
			v.zm = false
			ensureVisible(v)
		case "shift-down", "alt-down", "J", "+", "=":
			v.h = min(1+hh-v.r, v.h+1)
			v.zm = false
			ensureVisible(v)
		case "shift-left", "alt-left", "H", "<":
			v.w = max(16, v.w-1)
			v.zm = false
			ensureVisible(v)
		case "shift-right", "alt-right", "L", ">":
			v.w = min(cols-v.c, v.w+1)
			v.zm = false
			ensureVisible(v)
		case "enter", "esc", "q", " ":
			goto done
		}
	}
done:
	KMV = -1
	MSG = ""
	ensureVisible(v)
}

func hit(r, c int) *editorWin {
	for i := len(W) - 1; i >= 0; i-- {
		x := W[i]
		if r >= x.r && r < x.r+x.h && c >= x.c && c < x.c+x.w {
			return x
		}
	}
	return nil
}

func mouse(k string) {
	r, c := mouseR, mouseC
	hh := max(5, rows-3)
	if k == "release" {
		if DRG != nil {
			if DRG.mode == "sel" {
				normalizeSelection(DRG.v)
			}
			ensureVisible(DRG.v)
			DRG = nil
		}
		return
	}
	if k == "drag" {
		if DRG != nil {
			v := DRG.v
			switch DRG.mode {
			case "move":
				v.r = max(1, min(r-DRG.dr, 1+hh-v.h))
				v.c = max(0, min(c-DRG.dc, cols-v.w))
			case "sel":
				gw := gutterWidth(v)
				v.row = min(len(v.lines)-1, max(0, v.top+(r-v.r-1)))
				v.col = min(runeLen(v.lines[v.row]), max(0, v.lft+(c-v.c-1-gw)))
				ensureVisible(v)
			default:
				if DRG.ew {
					v.w = max(16, min(c+DRG.dc-v.c+1, cols-v.c))
				}
				if DRG.el {
					rt := v.c + v.w
					nc := max(0, min(c-DRG.dl, rt-16))
					v.w = rt - nc
					v.c = nc
				}
				if DRG.eh {
					v.h = max(5, min(r-v.r+1, 1+hh-v.r))
				}
				ensureVisible(v)
			}
		}
		return
	}
	if k == "wheelup" || k == "wheeldown" {
		if v := hit(r, c); v != nil {
			vh, _ := innerDims(v)
			if k == "wheelup" {
				v.top = max(0, v.top-3)
				if v.row >= v.top+vh {
					v.row = max(0, v.top+vh-1)
				}
			} else {
				maxTop := max(0, len(v.lines)-vh)
				v.top = min(maxTop, v.top+3)
				if v.row < v.top {
					v.row = v.top
				}
			}
		}
		return
	}
	if r == 0 {
		if i := menuat(c); i >= 0 {
			if a := domenu(i); a != "" {
				act(a)
			}
		}
		return
	}
	if r == rows-1 {
		for _, s := range SB {
			if c >= s.x0 && c < s.x1 {
				act(s.act)
				break
			}
		}
		return
	}
	if r == rows-2 {
		for _, t := range TB {
			if c >= t.x0 && c < t.x1 {
				selnum(t.num)
				break
			}
		}
		return
	}
	v := hit(r, c)
	if v == nil {
		return
	}
	wasHot := len(W) > 0 && W[len(W)-1].n == v.n
	focus(v)
	if r == v.r {
		if wasHot && v.w >= 12 && c >= v.c+2 && c <= v.c+4 {
			closeWin(v, false)
		} else if wasHot && v.w >= 12 && c >= v.c+v.w-5 && c <= v.c+v.w-3 {
			zoomx(v)
		} else if !v.zm {
			DRG = &dragState{v: v, mode: "move", dr: r - v.r, dc: c - v.c}
		}
	} else if r == v.r+v.h-1 || c == v.c+v.w-1 || c == v.c {
		ew := c == v.c+v.w-1 || (r == v.r+v.h-1 && c >= v.c+v.w-2)
		el := c == v.c || (r == v.r+v.h-1 && c <= v.c+1)
		eh := r == v.r+v.h-1
		dc := 0
		if ew {
			dc = v.c + v.w - 1 - c
		}
		dl := 0
		if el {
			dl = c - v.c
		}
		v.zm = false
		DRG = &dragState{v: v, mode: "size", dc: dc, dl: dl, ew: ew, el: el, eh: eh}
	} else {
		// Click inside editor area places cursor and starts drag selection
		gw := gutterWidth(v)
		v.row = min(len(v.lines)-1, max(0, v.top+(r-v.r-1)))
		v.col = min(runeLen(v.lines[v.row]), max(0, v.lft+(c-v.c-1-gw)))
		v.selActive = true
		v.markMode = false
		v.selR = v.row
		v.selC = v.col
		DRG = &dragState{v: v, mode: "sel"}
		ensureVisible(v)
	}
}

func writeOutPrompt(v *editorWin, alwaysAsk bool) bool {
	if v == nil {
		return false
	}
	if !alwaysAsk && v.filename != "" && v.filename != "untitled.txt" {
		return saveBuffer(v, v.filename)
	}
	def := v.filename
	if def == "" {
		def = "untitled.txt"
	}
	p, ok := ask("Write File", "File Name to Write:", def)
	if !ok {
		return false
	}
	if strings.TrimSpace(p) == "" {
		p = def
	}
	return saveBuffer(v, p)
}

func act(a string) {
	v := activeWin()
	switch a {
	case "new":
		openWin("")
	case "open":
		openFileDialog()
	case "save":
		writeOutPrompt(v, false)
	case "writeout", "saveas":
		writeOutPrompt(v, true)
	case "close":
		closeWin(v, false)
	case "quit":
		dirtyCount := 0
		for _, w := range W {
			if w.dirty {
				dirtyCount++
			}
		}
		if dirtyCount > 0 {
			if !yn(fmt.Sprintf("Quit and discard %d modified buffer(s)?", dirtyCount)) {
				return
			}
		}
		panic(exitErr(0))
	case "undo":
		if v != nil {
			popUndo(v)
		}
	case "redo":
		if v != nil {
			popRedo(v)
		}
	case "cut":
		if v != nil {
			cutSelection(v)
		}
	case "copy":
		if v != nil {
			copySelection(v)
		}
	case "paste":
		if v != nil {
			pasteClipboard(v)
		}
	case "delete":
		if v != nil {
			deleteChar(v)
		}
	case "selectall":
		if v != nil {
			selectAll(v)
		}
	case "mark":
		if v != nil {
			toggleMark(v)
		}
	case "timedate":
		if v != nil {
			insertTimeDate(v)
		}
	case "search":
		if v != nil {
			findDialog(v)
		}
	case "findnext":
		if v != nil {
			if Q == "" {
				findDialog(v)
			} else if !findNextInWin(v, Q, matchCase) {
				say(fmt.Sprintf("Cannot find %q", Q))
			}
		}
	case "findprev":
		if v != nil {
			if Q == "" {
				findDialog(v)
			} else if !findPrevInWin(v, Q, matchCase) {
				say(fmt.Sprintf("Cannot find %q", Q))
			}
		}
	case "replace":
		if v != nil {
			replaceDialog(v)
		}
	case "goto":
		if v == nil {
			return
		}
		if ans, ok := ask("Go To Line", "Line number:", ""); ok {
			if n, err := strconv.Atoi(strings.TrimSpace(ans)); err == nil {
				gotoLine(v, n)
			}
		}
	case "pos":
		if v == nil {
			return
		}
		first := ""
		if len(v.lines) > 0 {
			first = v.lines[0]
		}
		lang := detectLanguage(v.filename, first, cfg)
		say(fmt.Sprintf("%s [%s]  line %d/%d, col %d", winTitle(v), lang, v.row+1, len(v.lines), v.col+1))
	case "next":
		cyc(1)
	case "prev":
		cyc(-1)
	case "list":
		ws := sortedWins()
		items := make([]string, len(ws))
		topN := -1
		if v != nil {
			topN = v.n
		}
		at := 0
		for i, x := range ws {
			mk := " "
			if x.dirty {
				mk = "+"
			}
			items[i] = fmt.Sprintf("%d%s %s (%d lines)", x.n, mk, winTitle(x), len(x.lines))
			if x.n == topN {
				at = i
			}
		}
		if j := pick("Open Files", items, at); j >= 0 {
			focus(ws[j])
		}
	case "tile":
		tile(0)
	case "tileh":
		tile(1)
	case "tilev":
		tile(2)
	case "cascade":
		cascade()
	case "zoom":
		zoomx(v)
	case "move":
		kmove()
	case "config":
		configDialog()
	case "toggledark":
		if cfg == nil {
			cfg = loadBaseConfig()
		}
		setDarkMode(cfg, !cfg.DarkMode)
		st := "off"
		if cfg.DarkMode {
			st = "on"
		}
		say("Dark mode is " + st)
	case "togglesyn":
		cfg.SyntaxEnabled = !cfg.SyntaxEnabled
		st := "off"
		if cfg.SyntaxEnabled {
			st = "on"
		}
		say("Syntax highlighting is " + st)
	case "toggleln":
		cfg.LineNumbers = !cfg.LineNumbers
		for _, w := range W {
			ensureVisible(w)
		}
		st := "off"
		if cfg.LineNumbers {
			st = "on"
		}
		say("Line numbers " + st)
	case "redraw":
		tty(false)
		tty(true)
	case "help":
		note("Help", helpLines)
	case "about":
		noteDialog("About", []string{
			fmt.Sprintf("  nanoy %s (build %d), by David Levinson", ver, buildNumber),
			"  A multi-window text editor with Borland C / Turbo Vision UI.",
			"",
			"  Syntax highlighting: Python, Bash, C/C++, Go, Rust, TypeScript, JS.",
			"  User config overrides: " + configPath(),
		}, false)
	case "menu":
		if m := domenu(0); m != "" {
			act(m)
		}
	}
}

func handleNavKey(v *editorWin, k string) bool {
	extend := v.markMode
	base := k
	if strings.HasPrefix(base, "shift-") {
		extend = true
		base = strings.TrimPrefix(base, "shift-")
	} else if strings.HasPrefix(base, "ctrl-shift-") {
		extend = true
		base = "ctrl-" + strings.TrimPrefix(base, "ctrl-shift-")
	}
	switch base {
	case "up", "down", "pgup", "pgdn", "left", "right", "ctrl-left", "ctrl-right", "alt-left", "alt-right", "home", "end", "ctrl-home", "ctrl-end":
	default:
		return false
	}
	if !extend && (base == "left" || base == "right") {
		if s, e, ok := selectionBounds(v); ok {
			if base == "left" {
				v.row, v.col = s.row, s.col
			} else {
				v.row, v.col = e.row, e.col
			}
			clearSelection(v)
			ensureVisible(v)
			return true
		}
	}
	if extend {
		setSelectionAnchor(v)
	} else {
		clearSelection(v)
	}
	vh, _ := innerDims(v)
	switch base {
	case "up":
		if v.row > 0 {
			v.row--
		}
	case "down":
		if v.row < len(v.lines)-1 {
			v.row++
		}
	case "pgup":
		v.row = max(0, v.row-max(1, vh-1))
	case "pgdn":
		v.row = min(len(v.lines)-1, v.row+max(1, vh-1))
	case "left":
		if v.col > 0 {
			v.col--
		} else if v.row > 0 {
			v.row--
			v.col = runeLen(v.lines[v.row])
		}
	case "right":
		if v.col < runeLen(v.lines[v.row]) {
			v.col++
		} else if v.row < len(v.lines)-1 {
			v.row++
			v.col = 0
		}
	case "ctrl-left", "alt-left":
		moveWordLeft(v)
	case "ctrl-right", "alt-right":
		moveWordRight(v)
	case "home":
		v.col = 0
	case "end":
		v.col = runeLen(v.lines[v.row])
	case "ctrl-home":
		v.row, v.col = 0, 0
	default: // "ctrl-end"
		v.row = len(v.lines) - 1
		v.col = runeLen(v.lines[v.row])
	}
	ensureVisible(v)
	if extend && !v.markMode {
		normalizeSelection(v)
	}
	return true
}

func handleEditorKey(k string) {
	v := activeWin()
	if v == nil {
		return
	}
	if handleNavKey(v, k) {
		return
	}
	switch k {
	case "ctrl-w":
		act("close")
	case "ctrl-q":
		act("quit")
	case "ctrl-o":
		act("writeout")
	case "ctrl-s":
		act("save")
	case "ctrl-z":
		act("undo")
	case "ctrl-y", "ctrl-shift-z":
		act("redo")
	case "ctrl-x":
		act("cut")
	case "ctrl-c":
		act("copy")
	case "ctrl-v":
		act("paste")
	case "ctrl-a":
		act("selectall")
	case "ctrl-space", "alt-a":
		act("mark")
	case "ctrl-f":
		act("search")
	case "ctrl-h":
		act("replace")
	case "ctrl-g", "alt-g":
		act("goto")
	case "ctrl-n", "alt-w":
		act("findnext")
	case "shift-f8", "alt-p":
		act("findprev")
	case "ctrl-l":
		act("redraw")
	case "alt-c":
		act("pos")
	case "alt-m":
		act("move")
	case "alt-f":
		if m := domenu(0); m != "" {
			act(m)
		}
	case "alt-e":
		if m := domenu(1); m != "" {
			act(m)
		}
	case "alt-o":
		if m := domenu(3); m != "" {
			act(m)
		}
	case "alt-h":
		if m := domenu(4); m != "" {
			act(m)
		}
	case "enter", "shift-enter":
		splitLine(v)
	case "bs", "shift-bs":
		backspace(v)
	case "del", "shift-del":
		act("delete")
	case "tab":
		insertTab(v)
	default:
		if runeLen(k) == 1 {
			insertTextAtCursor(v, k)
		}
	}
}

func runEventLoop(files []string) {
	tty(true)
	setDrag(true)
	if len(files) == 0 {
		openWin("")
	} else {
		for _, f := range files {
			openWin(f)
		}
		if len(files) > 1 {
			tile(0)
			focus(W[0])
		}
	}
	var lastClock, lastDiskCheck int64
	escPending := false
	for {
		if nowMS()-lastDiskCheck >= diskCheckMS {
			lastDiskCheck = nowMS()
			checkDiskChanges()
		}
		if MSG != "" && nowMS() > MT {
			MSG = ""
			DIRTY = true
		}
		if nowMS()-lastClock >= 1000 {
			DIRTY = true
		}
		if DIRTY {
			draw()
			flush()
			lastClock = nowMS()
			DIRTY = false
		}
		k, ok := inkey(100)
		if !ok {
			continue
		}
		DIRTY = true
		if MSG != "" {
			MSG = ""
		}
		if k == "resize" {
			relayout()
			continue
		}
		if k == "eof" {
			panic(exitErr(0))
		}
		if escPending {
			escPending = false
			if k == "esc" {
				continue
			}
			if runeLen(k) == 1 {
				r := []rune(k)[0]
				if r >= 'A' && r <= 'Z' {
					r = r - 'A' + 'a'
				}
				k = "alt-" + string(r)
			}
		}
		switch {
		case k == "esc":
			escPending = true
		case k == "click" || k == "rclick" || k == "drag" || k == "release" || k == "wheelup" || k == "wheeldown":
			mouse(k)
		case fkMap[k] != "":
			act(fkMap[k])
		default:
			handleEditorKey(k)
		}
	}
}
