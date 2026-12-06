package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type chunkReader struct {
	c     []string
	delay time.Duration
}

func (r *chunkReader) Read(p []byte) (int, error) {
	for len(r.c) > 0 {
		c := r.c[0]
		r.c = r.c[1:]
		if c != "" {
			if r.delay > 0 {
				time.Sleep(r.delay)
			}
			return copy(p, c), nil
		}
	}
	return 0, io.EOF
}

func runNanoy(t *testing.T, keysIn string, args ...string) (string, int) {
	t.Helper()
	resetTerm()
	resetUI()
	var b bytes.Buffer
	oi, oo := in, out
	in, out = &chunkReader{c: strings.Split(keysIn, "\x00")}, &b
	defer func() {
		in, out = oi, oo
	}()
	code := runCLI(args)
	return strings.TrimRight(b.String(), "\n"), code
}

func scr(r int) string {
	ensure()
	var b strings.Builder
	for c := 0; c < cols; c++ {
		b.WriteRune(back[r*cols+c].r)
	}
	return strings.TrimRight(b.String(), " ")
}

func TestRuneHelpers(t *testing.T) {
	if runeLen("héllo") != 5 {
		t.Fatalf("runeLen: %d", runeLen("héllo"))
	}
	if runeAt("héllo", 1) != "é" || runeAt("héllo", -1) != "o" {
		t.Fatalf("runeAt failed")
	}
	if got := runeSlice("héllo", 1, -1); got != "éll" {
		t.Fatalf("runeSlice: %q", got)
	}
	if got := runePad("ab", -4); got != "  ab" {
		t.Fatalf("runePad: %q", got)
	}
	if got := runeIdx("héllo", "ll"); got != 2 {
		t.Fatalf("runeIdx: %d", got)
	}
}

func TestTermDecodeAndStyles(t *testing.T) {
	resetTerm()
	if _, ok := tryStyle("invalid_color_xyz"); ok {
		t.Fatal("expected tryStyle to reject invalid style")
	}
	if id := safeStyle("invalid_color_xyz", "bold white on_blue"); id != style("bold white on_blue") {
		t.Fatal("safeStyle did not return fallback")
	}
	// Shading must succeed and produce a distinct style
	base := style("bold white on_blue")
	sh := shadeStyle(base, 0.5)
	if sh == base {
		t.Fatal("expected shadeStyle to darken style")
	}
	// Key decoding
	ks := decode([]byte("\x1bg\x1bW\x1b[A\x1b[24~\x1b[<0;5;3M"))
	want := []string{"alt-g", "alt-w", "up", "f12", "\x00click;2;4"}
	if len(ks) != len(want) {
		t.Fatalf("decode got %q want %q", ks, want)
	}
	for i := range want {
		if ks[i] != want[i] {
			t.Fatalf("decode[%d] = %q want %q", i, ks[i], want[i])
		}
	}
}

func TestConfigBaseAndOverride(t *testing.T) {
	tmp := t.TempDir()
	cfgFile := filepath.Join(tmp, ".nanoy")
	t.Setenv("NANOY_CONFIG", cfgFile)

	base := loadBaseConfig()
	for _, tc := range []struct {
		file string
		lang string
	}{
		{"app.py", "python"},
		{"run.sh", "bash"},
		{"main.c", "c"},
		{"main.cpp", "cpp"},
		{"main.go", "go"},
		{"lib.rs", "rust"},
		{"app.ts", "typescript"},
		{"app.js", "javascript"},
		{".bashrc", "bash"},
	} {
		if got := detectLanguage(tc.file, "", base); got != tc.lang {
			t.Errorf("detectLanguage(%q) = %q, want %q", tc.file, got, tc.lang)
		}
	}
	if got := detectLanguage("script", "#!/usr/bin/env python3", base); got != "python" {
		t.Errorf("shebang python failed: %q", got)
	}

	// Override .py keyword color and save to .nanoy
	custom := cloneConfig(base)
	py := custom.Extensions[".py"]
	py.Colors.Keyword = "bold red"
	custom.Extensions[".py"] = py
	if err := saveConfig(custom); err != nil {
		t.Fatalf("saveConfig: %v", err)
	}

	reloaded, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	cs, lang := resolveColors("test.py", "", reloaded)
	if lang != "python" || cs.Keyword != "bold red" {
		t.Fatalf("resolved .py got lang=%q keyword=%q", lang, cs.Keyword)
	}
	// Other extensions retain base config defaults
	csGo, langGo := resolveColors("main.go", "", reloaded)
	if langGo != "go" || csGo.Keyword != base.DefaultColors.Keyword {
		t.Fatalf("resolved .go got lang=%q keyword=%q", langGo, csGo.Keyword)
	}
}

func TestSyntaxHighlighting(t *testing.T) {
	// Python multiline triple quote + decorator
	r0, s0 := highlightLine("python", "@dec", hlState{})
	if r0[0] != RolePreprocessor || s0.mode != hlNone {
		t.Fatalf("python decorator: %v %v", r0, s0)
	}
	r1, s1 := highlightLine("python", `x = """hello`, hlState{})
	if s1.mode != hlTripleDQ || r1[4] != RoleString {
		t.Fatalf("python triple quote open: %v %v", r1, s1)
	}
	r2, s2 := highlightLine("python", `world"""`, s1)
	if s2.mode != hlNone || r2[0] != RoleString {
		t.Fatalf("python triple quote close: %v %v", r2, s2)
	}

	// Bash shebang + variable
	rb, _ := highlightLine("bash", "#!/bin/bash", hlState{})
	if rb[0] != RolePreprocessor {
		t.Fatalf("bash shebang: %v", rb)
	}
	rb2, _ := highlightLine("bash", `echo "$HOME"`, hlState{})
	if rb2[0] != RoleFunction || rb2[6] != RoleString {
		t.Fatalf("bash echo: %v", rb2)
	}

	// C preprocessor + multiline comment
	rc, sc := highlightLine("c", "#include <stdio.h>", hlState{})
	if rc[0] != RolePreprocessor || sc.mode != hlNone {
		t.Fatalf("c include: %v", rc)
	}
	_, sc1 := highlightLine("c", "/* start", hlState{})
	rc2, sc2 := highlightLine("c", "end */ int x = 1;", sc1)
	if sc2.mode != hlNone || rc2[0] != RoleComment || rc2[7] != RoleType || rc2[15] != RoleNumber {
		t.Fatalf("c block comment: %v %v", rc2, sc2)
	}

	// Go raw backtick string across lines
	_, sg1 := highlightLine("go", "s := `hello", hlState{})
	rg2, sg2 := highlightLine("go", "world`", sg1)
	if sg2.mode != hlNone || rg2[0] != RoleString {
		t.Fatalf("go raw string: %v %v", rg2, sg2)
	}

	// Rust attribute, macro, nested comment, lifetime
	rr, _ := highlightLine("rust", "#[derive(Debug)]", hlState{})
	if rr[0] != RolePreprocessor {
		t.Fatalf("rust attr: %v", rr)
	}
	rr2, _ := highlightLine("rust", `println!("hi")`, hlState{})
	if rr2[0] != RolePreprocessor {
		t.Fatalf("rust macro: %v", rr2)
	}
	_, sr1 := highlightLine("rust", "/* a /* b */", hlState{})
	if sr1.mode != hlBlockComment || sr1.nest != 1 {
		t.Fatalf("rust nested comment: %+v", sr1)
	}

	// TypeScript & JavaScript
	rts, _ := highlightLine("typescript", "interface User { id: number }", hlState{})
	if rts[0] != RoleKeyword || rts[21] != RoleType {
		t.Fatalf("ts roles: %v", rts)
	}
	rjs, _ := highlightLine("javascript", "const f = () => `ok`", hlState{})
	if rjs[0] != RoleKeyword || rjs[16] != RoleString {
		t.Fatalf("js roles: %v", rjs)
	}
}

func TestEditorOperations(t *testing.T) {
	cfg = loadBaseConfig()
	resetUI()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "note.py")

	v := openWin(path)
	insertTextAtCursor(v, "def foo():")
	splitLine(v)
	insertTab(v)
	insertTextAtCursor(v, "return 42")

	if len(v.lines) != 2 || v.lines[0] != "def foo():" || v.lines[1] != "    return 42" {
		t.Fatalf("unexpected lines: %q", v.lines)
	}
	if !v.dirty {
		t.Fatal("expected dirty=true")
	}

	// Cut & paste line
	v.row = 1
	cutLine(v)
	if CB != "    return 42" || len(v.lines) != 1 {
		t.Fatalf("cutLine failed: CB=%q lines=%q", CB, v.lines)
	}
	pasteClipboard(v)
	if len(v.lines) != 2 || v.lines[0] != "    return 42" {
		t.Fatalf("pasteClipboard failed: %q", v.lines)
	}

	// Undo
	popUndo(v)
	if len(v.lines) != 1 {
		t.Fatalf("popUndo failed: %q", v.lines)
	}

	// Search & Goto
	v.lines = []string{"alpha", "beta", "gamma alpha"}
	v.row, v.col = 0, 0
	if !searchInWin(v, "alpha") || v.row != 2 || v.col != 6 {
		t.Fatalf("searchInWin failed: row=%d col=%d", v.row, v.col)
	}
	gotoLine(v, 2)
	if v.row != 1 {
		t.Fatalf("gotoLine failed: row=%d", v.row)
	}

	// Save and reload
	if !saveBuffer(v, path) {
		t.Fatal("saveBuffer failed")
	}
	if v.dirty {
		t.Fatal("expected dirty=false after save")
	}
	lines, _ := loadBuffer(path)
	if strings.Join(lines, "\n") != "alpha\nbeta\ngamma alpha" {
		t.Fatalf("reloaded content mismatch: %q", lines)
	}
}

func TestNanoyCLIFlagsAndEndToEnd(t *testing.T) {
	outStr, code := runNanoy(t, "", "-v")
	if code != 0 || !strings.Contains(outStr, "nanoy 1.0") {
		t.Fatalf("-v got %q code %d", outStr, code)
	}
	outStr, code = runNanoy(t, "", "-h")
	if code != 0 || !strings.Contains(outStr, "usage: nanoy") {
		t.Fatalf("-h got %q code %d", outStr, code)
	}

	// Multi-file session: open a.py and b.go, edit a.py, save via Ctrl-O,
	// open Config Dialog via F12, change a color, save .nanoy, and exit.
	tmp := t.TempDir()
	f1 := filepath.Join(tmp, "a.py")
	f2 := filepath.Join(tmp, "b.go")
	cfgFile := filepath.Join(tmp, ".nanoy")
	t.Setenv("NANOY_CONFIG", cfgFile)

	if err := os.WriteFile(f1, []byte("def hi():\n    pass\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Sequence:
	// 1. Type "# " at start of a.py
	// 2. Ctrl-O + Enter to write a.py
	// 3. F12 to open Syntax Colors dialog -> Right arrow to cycle Background color -> Enter to save ~/.nanoy
	// 4. Ctrl-Q to quit
	seq := strings.Join([]string{
		"# ",
		"\x0f", "\r",
		"\x1b[24~", "\x1b[C", "\r",
		"\x11",
	}, "\x00")
	_, code = runNanoy(t, seq, f1, f2)
	if code != 0 {
		t.Fatalf("end-to-end exit code %d", code)
	}

	// Check saved file a.py
	got1, err := os.ReadFile(f1)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(got1), "# def hi():") {
		t.Fatalf("saved a.py unexpected: %q", string(got1))
	}

	// Check saved .nanoy config file
	if _, err := os.Stat(cfgFile); err != nil {
		t.Fatalf("expected .nanoy config file to be written: %v", err)
	}
	reloaded, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig after dialog save: %v", err)
	}
	csPy, _ := resolveColors(f1, "", reloaded)
	base := loadBaseConfig()
	if csPy.Background == base.DefaultColors.Background {
		t.Fatalf("expected F12 dialog Right arrow + Enter to change .py background from %q", base.DefaultColors.Background)
	}

	// Verify Borland chrome (menu bar + bottom tab strip showing both files)
	if !strings.Contains(scr(0), "File") || !strings.Contains(scr(0), "Options") {
		t.Fatalf("menu bar missing expected entries: %q", scr(0))
	}
	if !strings.Contains(scr(rows-2), "a.py") || !strings.Contains(scr(rows-2), "b.go") {
		t.Fatalf("tab strip missing open files: %q", scr(rows-2))
	}
}

func TestDarkModeDefaultAndToggle(t *testing.T) {
	tmp := t.TempDir()
	cfgFile := filepath.Join(tmp, ".nanoy")
	t.Setenv("NANOY_CONFIG", cfgFile)

	// 1. Default base config has DarkMode enabled and dark grey background
	base := loadBaseConfig()
	if !base.DarkMode {
		t.Fatal("expected DarkMode to be enabled by default")
	}
	if base.DefaultColors.Background != "c235" {
		t.Fatalf("expected default dark background c235, got %q", base.DefaultColors.Background)
	}

	// 2. Omitting dark_mode in .nanoy still defaults to true
	if err := os.WriteFile(cfgFile, []byte("{\"line_numbers\": true}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if !loaded.DarkMode || !loaded.LineNumbers {
		t.Fatalf("expected DarkMode=true and LineNumbers=true, got DarkMode=%v LineNumbers=%v", loaded.DarkMode, loaded.LineNumbers)
	}

	// 3. Draw in Dark Mode uses dark grey UI chrome and c235 editor background
	resetTerm()
	resetUI()
	cfg = cloneConfig(base)
	openWin("")
	draw()
	menuBg := styleMeta[back[0].s].bg
	winBorderBg := styleMeta[back[1*cols].s].bg
	winInnerBg := styleMeta[back[2*cols+2].s].bg
	if menuBg != 236 {
		t.Fatalf("expected dark mode menu bar bg 236, got %d", menuBg)
	}
	if winBorderBg != 235 || winInnerBg != 235 {
		t.Fatalf("expected dark mode window bg 235 (border=%d inner=%d)", winBorderBg, winInnerBg)
	}
	for _, spec := range []string{
		darkTheme.desktop, darkTheme.bar, darkTheme.barKey, darkTheme.menuSel,
		darkTheme.menuBox, darkTheme.menuBorder, darkTheme.tabBar, darkTheme.tabActive,
		darkTheme.tabDirty, darkTheme.msgBar, darkTheme.panelFill, darkTheme.panelBorder,
		darkTheme.panelClose, darkTheme.panelHint, darkTheme.btn, darkTheme.btnDef,
		darkTheme.btnKey, darkTheme.btnDefKey, darkTheme.btnShadow, darkTheme.input,
		darkTheme.inputArrow, darkTheme.listItem, darkTheme.listSel, darkTheme.listSelBlur,
		darkTheme.hdr, darkTheme.hdrActive, darkTheme.winBorder, darkTheme.winBorderHot,
		darkTheme.winIconHot, darkTheme.winDrag, darkTheme.gutter,
	} {
		if strings.Contains(spec, "blue") || strings.Contains(spec, "cyan") || strings.Contains(spec, "c24") && !strings.Contains(spec, "c244") && !strings.Contains(spec, "c245") && !strings.Contains(spec, "c246") && !strings.Contains(spec, "c248") {
			t.Fatalf("darkTheme should not contain blue/cyan/c24, found %q", spec)
		}
	}
	if tabBg := styleMeta[back[(rows-2)*cols+1].s].bg; tabBg != 255 {
		t.Fatalf("expected dark mode active tab bg 255 (bright white), got %d", tabBg)
	}

	// 4. Options -> Dark mode menu item exists and act("toggledark") switches to classic blue/silver theme
	hasDarkMenu := false
	for _, it := range mi[3] {
		if it.action == "toggledark" && it.label == "Dark mode" {
			hasDarkMenu = true
		}
	}
	if !hasDarkMenu {
		t.Fatal("expected 'Dark mode' item in Options menu")
	}
	act("toggledark")
	if cfg.DarkMode {
		t.Fatal("expected DarkMode=false after toggledark")
	}
	if cfg.DefaultColors.Background != "blue" {
		t.Fatalf("expected classic background blue after toggling dark mode off, got %q", cfg.DefaultColors.Background)
	}
	draw()
	if got := styleMeta[back[0].s].bg; got != 7 {
		t.Fatalf("expected classic menu bar bg 7, got %d", got)
	}
	if got := styleMeta[back[2*cols+2].s].bg; got != 4 {
		t.Fatalf("expected classic editor bg 4 (blue), got %d", got)
	}

	// Custom background is preserved when toggling Dark Mode
	cfg.DefaultColors.Background = "black"
	act("toggledark")
	if !cfg.DarkMode || cfg.DefaultColors.Background != "black" {
		t.Fatalf("expected custom background black to be preserved, got DarkMode=%v bg=%q", cfg.DarkMode, cfg.DefaultColors.Background)
	}

	// 5. End-to-end: F12 -> 'd' toggles dark mode off -> Enter saves dark_mode=false -> Ctrl-Q quits
	_ = os.Remove(cfgFile)
	seq := strings.Join([]string{
		"\x1b[24~", "d", "\r",
		"\x11",
	}, "\x00")
	_, code := runNanoy(t, seq)
	if code != 0 {
		t.Fatalf("end-to-end exit code %d", code)
	}
	reloaded, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig after F12 dark toggle: %v", err)
	}
	if reloaded.DarkMode {
		t.Fatal("expected dark_mode=false to be persisted after F12 + d + Enter")
	}
	if reloaded.DefaultColors.Background != "blue" {
		t.Fatalf("expected classic blue background persisted when dark_mode=false, got %q", reloaded.DefaultColors.Background)
	}
}

func TestOpenFileDialogWindows11Layout(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("NANOY_CONFIG", filepath.Join(tmp, ".nanoy"))
	sub := filepath.Join(tmp, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "top.txt"), []byte("hello top\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "nested.go"), []byte("package sub\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. Folder tree and directory entries helpers
	nodes, curIdx := buildFolderTree(tmp)
	if curIdx < 0 || curIdx >= len(nodes) || !nodes[curIdx].isCurrent {
		t.Fatalf("expected valid current folder node, got curIdx=%d", curIdx)
	}
	hasSubNode := false
	for _, n := range nodes {
		if n.path == sub {
			hasSubNode = true
		}
	}
	if !hasSubNode {
		t.Fatalf("expected child folder 'sub' in folder tree: %+v", nodes)
	}

	ents, err := readDirEntries(tmp)
	if err != nil {
		t.Fatalf("readDirEntries: %v", err)
	}
	if len(ents) < 3 || ents[0].name != ".." || !ents[1].isDir || ents[1].name != "sub" || ents[2].isDir || ents[2].name != "top.txt" {
		t.Fatalf("unexpected sorted directory entries (parent, dirs first, files second): %+v", ents)
	}

	// 2. End-to-end F6 Open File dialog: verify layout, type filename, navigate dir, and open files
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = os.Chdir(origWD)
	}()

	var sawDialog bool
	var sawFolders, sawName, sawFilename, sawSub, sawTop bool
	afterFlush = func() {
		var lines []string
		for r := 0; r < rows; r++ {
			lines = append(lines, scr(r))
		}
		all := strings.Join(lines, "\n")
		if strings.Contains(all, "Open File") && strings.Contains(all, "File name:") {
			sawDialog = true
			if strings.Contains(all, "Folders") {
				sawFolders = true
			}
			if strings.Contains(all, "Name") && strings.Contains(all, "Size") {
				sawName = true
			}
			if strings.Contains(all, "File name:") {
				sawFilename = true
			}
			if strings.Contains(all, "sub/") {
				sawSub = true
			}
			if strings.Contains(all, "top.txt") {
				sawTop = true
			}
		}
	}
	defer func() {
		afterFlush = nil
	}()

	// Sequence:
	// - F6 -> type "top.txt" -> Enter (opens top.txt)
	// - F6 -> type "sub" -> Enter (navigates into sub/) -> type "nested.go" -> Enter (opens sub/nested.go)
	// - Ctrl-Q (exits cleanly since buffers aren't dirty)
	seq := strings.Join([]string{
		"\x1b[17~", "top.txt", "\r",
		"\x1b[17~", "sub", "\r", "nested.go", "\r",
		"\x11",
	}, "\x00")
	_, code := runNanoy(t, seq)
	if code != 0 {
		t.Fatalf("Open File dialog end-to-end exit code %d", code)
	}

	if !sawDialog || !sawFolders || !sawName || !sawFilename || !sawSub || !sawTop {
		t.Fatalf("dialog missing expected two-pane elements: dialog=%v folders=%v name=%v filename=%v sub=%v top=%v",
			sawDialog, sawFolders, sawName, sawFilename, sawSub, sawTop)
	}
	if !strings.Contains(scr(rows-2), "top.txt") || !strings.Contains(scr(rows-2), "nested.go") {
		t.Fatalf("expected both top.txt and nested.go open in tab strip, got: %q", scr(rows-2))
	}

	// 3. F6 -> Up moves to directory pane; Down selects "sub/", Enter enters it, Down selects "nested.go", Enter opens it
	seqBrowse := strings.Join([]string{
		"\x1b[17~", "\x1b[A", "\x1b[B", "\r", "\x1b[B", "\r",
		"\x11",
	}, "\x00")
	_, code = runNanoy(t, seqBrowse)
	if code != 0 {
		t.Fatalf("F6 directory navigation end-to-end exit code %d", code)
	}
	if !strings.Contains(scr(rows-2), "nested.go") {
		t.Fatalf("expected nested.go opened via F6 directory navigation, tab strip: %q", scr(rows-2))
	}
}

func TestMenuNoFirstLetterHighlight(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("NANOY_CONFIG", filepath.Join(tmp, ".nanoy"))

	for _, it := range mi[0] {
		if it.action == "browse" || strings.Contains(it.label, "Browse") {
			t.Fatalf("unexpected browse item in File menu: %+v", it)
		}
	}

	var checkedBar, checkedDropdown, sawBrowse, sawOptions bool
	afterFlush = func() {
		// Check top menu bar "File" at MX[0]..MX[0]+5 has uniform style on 'F' and 'i'
		if back[MX[0]+1].r == 'F' && back[MX[0]+2].r == 'i' {
			checkedBar = true
			if back[MX[0]+1].s != back[MX[0]+2].s {
				t.Errorf("expected uniform style across menu bar label 'File', got F=%d i=%d", back[MX[0]+1].s, back[MX[0]+2].s)
			}
		}
		// When File dropdown is open (row 2 has "New buffer"), verify 'N' and 'e' share the same style
		row2 := scr(2)
		if idx := strings.Index(row2, "New buffer"); idx >= 0 {
			checkedDropdown = true
			c0 := idx
			if back[2*cols+c0].s != back[2*cols+c0+1].s {
				t.Errorf("expected uniform style across dropdown label 'New buffer', got N=%d e=%d", back[2*cols+c0].s, back[2*cols+c0+1].s)
			}
		}
		for r := 0; r < rows; r++ {
			line := scr(r)
			if strings.Contains(line, "Browse directory") {
				sawBrowse = true
			}
			if strings.Contains(line, "Syntax colors...") {
				sawOptions = true
			}
		}
	}
	defer func() {
		afterFlush = nil
	}()

	// F10 opens File menu, Esc closes it, Alt-O opens Options menu, Esc closes it, Ctrl-Q quits
	seq := strings.Join([]string{"\x1b[21~", "\x1b", "\x1bo", "\x1b", "\x11"}, "\x00")
	_, code := runNanoy(t, seq)
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	if !checkedBar || !checkedDropdown {
		t.Fatalf("did not observe menu bar (%v) and dropdown (%v)", checkedBar, checkedDropdown)
	}
	if sawBrowse {
		t.Fatal("File menu should not display Browse directory...")
	}
	if !sawOptions {
		t.Fatal("expected Alt-O to open Options menu")
	}
}

func TestFindNextShortcuts(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("NANOY_CONFIG", filepath.Join(tmp, ".nanoy"))
	f := filepath.Join(tmp, "notes.txt")
	content := "alpha target one\nbeta target two\ngamma target three\n"
	if err := os.WriteFile(f, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	// Edit menu should advertise C-n for Find next
	foundMenu := false
	for _, it := range mi[1] {
		if it.action == "findnext" {
			foundMenu = true
			if it.key != "C-n" {
				t.Fatalf("expected Edit -> Find next shortcut 'C-n', got %q", it.key)
			}
		}
	}
	if !foundMenu {
		t.Fatal("missing findnext item in Edit menu")
	}

	var posMsgs []string
	afterFlush = func() {
		line := scr(rows - 1)
		if strings.Contains(line, "notes.txt") && strings.Contains(line, "line ") {
			posMsgs = append(posMsgs, line)
		}
	}
	defer func() {
		afterFlush = nil
	}()

	// Sequence:
	// 1. Ctrl-W -> "target" -> Enter (line 1), Ctrl-C
	// 2. Ctrl-N (line 2), Ctrl-C
	// 3. Esc then 'w' in separate reads (line 3), Ctrl-C
	// 4. Alt-W (wraps to line 1), Ctrl-C
	// 5. Esc then Esc then 'w' (cancels Esc prefix and inserts 'w', does not move off line 1), Ctrl-C
	// 6. Ctrl-Z (undo 'w' insert so buffer is clean), Ctrl-Q
	seq := strings.Join([]string{
		"\x17", "target", "\r", "\x03",
		"\x0e", "\x03",
		"\x1b", "w", "\x03",
		"\x1bw", "\x03",
		"\x1b", "\x1b", "w", "\x03",
		"\x1a", "\x11",
	}, "\x00")
	_, code := runNanoy(t, seq, f)
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}

	wantLines := []string{"line 1/4, col 7", "line 2/4, col 6", "line 3/4, col 7", "line 1/4, col 7", "line 1/4, col 8"}
	if len(posMsgs) != len(wantLines) {
		t.Fatalf("expected %d position messages, got %d: %q", len(wantLines), len(posMsgs), posMsgs)
	}
	for i, w := range wantLines {
		if !strings.Contains(posMsgs[i], w) {
			t.Fatalf("step %d: expected %q in %q", i, w, posMsgs[i])
		}
	}
}
