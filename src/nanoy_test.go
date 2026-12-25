package main

import (
	"bytes"
	"fmt"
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

func TestAboutShowsVersionAndBuild(t *testing.T) {
	t.Setenv("NANOY_CONFIG", filepath.Join(t.TempDir(), ".nanoy"))

	var aboutText string
	previousAfterFlush := afterFlush
	afterFlush = func() {
		var lines []string
		for r := 0; r < rows; r++ {
			lines = append(lines, scr(r))
		}
		frame := strings.Join(lines, "\n")
		if strings.Contains(frame, "by David Levinson") {
			aboutText = frame
		}
	}
	defer func() { afterFlush = previousAfterFlush }()

	seq := strings.Join([]string{"\x1b", "h", "\x1b[B", "\r", "x", "\x11"}, "\x00")
	_, code := runNanoy(t, seq)
	if code != 0 {
		t.Fatalf("About end-to-end exit code %d", code)
	}
	want := fmt.Sprintf("nanoy %s (build %d), by David Levinson", ver, buildNumber)
	if !strings.Contains(aboutText, want) {
		t.Fatalf("About should show %q, got:\n%s", want, aboutText)
	}
	if strings.Contains(aboutText, "Up/Down scroll") {
		t.Fatalf("About should not show scroll hint when nothing scrolls, got:\n%s", aboutText)
	}
	if strings.Contains(aboutText, "any key closes") {
		t.Fatalf("About should not show a close hint, got:\n%s", aboutText)
	}
}

func TestHelpShowsScrollHint(t *testing.T) {
	t.Setenv("NANOY_CONFIG", filepath.Join(t.TempDir(), ".nanoy"))

	var helpText string
	previousAfterFlush := afterFlush
	afterFlush = func() {
		var lines []string
		for r := 0; r < rows; r++ {
			lines = append(lines, scr(r))
		}
		frame := strings.Join(lines, "\n")
		if strings.Contains(frame, "EDIT SHORTCUTS") {
			helpText = frame
		}
	}
	defer func() { afterFlush = previousAfterFlush }()

	seq := strings.Join([]string{"\x1bOP", "x", "\x11"}, "\x00")
	_, code := runNanoy(t, seq)
	if code != 0 {
		t.Fatalf("Help end-to-end exit code %d", code)
	}
	wantHint := "Up/Down scroll, Esc or any key closes"
	if !strings.Contains(helpText, wantHint) {
		t.Fatalf("Help should show %q, got:\n%s", wantHint, helpText)
	}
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
	ks := decode([]byte("\x1bg\x1bW\x1b[A\x1b[24~\x1b[<0;5;3M\x08\x7f\x1b[1;2C\x1b[19;2~\x1b[1;6C"))
	want := []string{"alt-g", "alt-w", "up", "f12", "\x00click;2;4", "ctrl-h", "bs", "shift-right", "shift-f8", "ctrl-shift-right"}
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

	// Select, Copy, Cut, Paste (inline & replacing selection)
	v.row, v.col = 0, 4
	setSelectionAnchor(v)
	v.col = 7 // "foo"
	if got := selectedText(v); got != "foo" {
		t.Fatalf("selectedText = %q, want %q", got, "foo")
	}
	copySelection(v)
	if CB != "foo" {
		t.Fatalf("copySelection failed: CB=%q", CB)
	}
	cutSelection(v)
	if CB != "foo" || v.lines[0] != "def ():" || hasSelection(v) {
		t.Fatalf("cutSelection failed: CB=%q line0=%q sel=%v", CB, v.lines[0], hasSelection(v))
	}
	pasteClipboard(v)
	if v.lines[0] != "def foo():" {
		t.Fatalf("pasteClipboard failed: %q", v.lines[0])
	}

	// Undo & Redo
	popUndo(v)
	if v.lines[0] != "def ():" {
		t.Fatalf("popUndo failed: %q", v.lines[0])
	}
	popRedo(v)
	if v.lines[0] != "def foo():" {
		t.Fatalf("popRedo failed: %q", v.lines[0])
	}
	// New edit clears redo stack
	insertTextAtCursor(v, "x")
	if len(v.redo) != 0 {
		t.Fatalf("expected redo stack cleared on new edit, got %d", len(v.redo))
	}
	popUndo(v)

	// Select All + Delete + Undo
	selectAll(v)
	if got := selectedText(v); got != "def foo():\n    return 42" {
		t.Fatalf("selectAll text = %q", got)
	}
	deleteChar(v)
	if len(v.lines) != 1 || v.lines[0] != "" {
		t.Fatalf("deleteChar on selectAll failed: %q", v.lines)
	}
	popUndo(v)
	if len(v.lines) != 2 {
		t.Fatalf("undo after selectAll delete failed: %q", v.lines)
	}

	// Find Next, Find Prev, Replace, Replace All, Goto
	v.lines = []string{"Alpha one", "beta ALPHA two", "gamma alpha"}
	v.row, v.col = 0, 0
	clearSelection(v)
	if !findNextInWin(v, "alpha", false) || v.row != 0 || v.col != 5 || selectedText(v) != "Alpha" {
		t.Fatalf("case-insensitive findNext failed: row=%d col=%d sel=%q", v.row, v.col, selectedText(v))
	}
	if !findNextInWin(v, "alpha", true) || v.row != 2 || v.col != 11 || selectedText(v) != "alpha" {
		t.Fatalf("case-sensitive findNext failed: row=%d col=%d sel=%q", v.row, v.col, selectedText(v))
	}
	if !findPrevInWin(v, "alpha", false) || v.row != 1 || selectedText(v) != "ALPHA" {
		t.Fatalf("case-insensitive findPrev failed: row=%d col=%d sel=%q", v.row, v.col, selectedText(v))
	}
	if !replaceCurrentInWin(v, "alpha", "BETA", false) || v.lines[1] != "beta BETA two" {
		t.Fatalf("replaceCurrentInWin failed: %q", v.lines)
	}
	if cnt := replaceAllInWin(v, "alpha", "omega", false); cnt != 2 || v.lines[0] != "omega one" || v.lines[2] != "gamma omega" {
		t.Fatalf("replaceAllInWin failed: cnt=%d lines=%q", cnt, v.lines)
	}
	popUndo(v)
	if v.lines[0] != "Alpha one" || v.lines[2] != "gamma alpha" {
		t.Fatalf("undo after replaceAllInWin should revert all in one step: %q", v.lines)
	}

	v.lines = []string{"alpha", "beta", "gamma alpha"}
	v.row, v.col = 0, 0
	clearSelection(v)
	if !searchInWin(v, "alpha") || v.row != 0 || v.col != 5 {
		t.Fatalf("searchInWin first match failed: row=%d col=%d", v.row, v.col)
	}
	if !searchInWin(v, "alpha") || v.row != 2 || v.col != 11 {
		t.Fatalf("searchInWin second match failed: row=%d col=%d", v.row, v.col)
	}
	gotoLine(v, 2)
	if v.row != 1 || v.col != 0 {
		t.Fatalf("gotoLine failed: row=%d col=%d", v.row, v.col)
	}

	// Time/Date inserts non-empty timestamp
	insertTimeDate(v)
	if v.lines[1] == "beta" || !strings.Contains(v.lines[1], "beta") {
		t.Fatalf("insertTimeDate failed: %q", v.lines[1])
	}
	popUndo(v)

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
	if code != 0 || !strings.Contains(outStr, "nanoy 1.2") {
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

	// 1. Default base config uses the classic theme and colors.
	base := loadBaseConfig()
	if base.DarkMode {
		t.Fatal("expected DarkMode to be disabled by default")
	}
	if base.DefaultColors.Background != "c17" || base.DefaultColors.Comment != "c7" {
		t.Fatalf("expected default classic colors background=c17 comment=c7, got background=%q comment=%q", base.DefaultColors.Background, base.DefaultColors.Comment)
	}

	// 2. Missing and partial user configs still use the classic default.
	loaded, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig without user config: %v", err)
	}
	if loaded.DarkMode || loaded.DefaultColors.Background != "c17" || loaded.DefaultColors.Comment != "c7" {
		t.Fatalf("expected classic defaults without user config, got DarkMode=%v background=%q comment=%q", loaded.DarkMode, loaded.DefaultColors.Background, loaded.DefaultColors.Comment)
	}
	if err := os.WriteFile(cfgFile, []byte("{\"line_numbers\": true}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err = loadConfig()
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if loaded.DarkMode || !loaded.LineNumbers || loaded.DefaultColors.Background != "c17" || loaded.DefaultColors.Comment != "c7" {
		t.Fatalf("expected classic defaults and LineNumbers=true, got DarkMode=%v LineNumbers=%v background=%q comment=%q", loaded.DarkMode, loaded.LineNumbers, loaded.DefaultColors.Background, loaded.DefaultColors.Comment)
	}

	// The nil-config fallback also selects classic mode.
	cfg = nil
	previewDarkMode = nil
	if isDarkMode() {
		t.Fatal("expected nil-config theme fallback to be classic")
	}

	// Startup rendering uses classic chrome and c17 editor background.
	resetTerm()
	resetUI()
	cfg = cloneConfig(loaded)
	openWin("")
	draw()
	menuBg := styleMeta[back[0].s].bg
	winBorderBg := styleMeta[back[1*cols].s].bg
	winInnerBg := styleMeta[back[2*cols+2].s].bg
	if menuBg != 7 {
		t.Fatalf("expected classic menu bar bg 7, got %d", menuBg)
	}
	if winBorderBg != 17 || winInnerBg != 17 {
		t.Fatalf("expected classic window bg 17 (border=%d inner=%d)", winBorderBg, winInnerBg)
	}

	// Explicitly enabling Dark Mode still selects the dark defaults.
	if err := os.WriteFile(cfgFile, []byte("{\"dark_mode\": true}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	loadedDark, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig dark_mode=true: %v", err)
	}
	if !loadedDark.DarkMode || loadedDark.DefaultColors.Background != "c235" || loadedDark.DefaultColors.Comment != "c246" {
		t.Fatalf("expected dark defaults from explicit dark_mode=true, got DarkMode=%v background=%q comment=%q", loadedDark.DarkMode, loadedDark.DefaultColors.Background, loadedDark.DefaultColors.Comment)
	}
	if err := os.WriteFile(cfgFile, []byte("{\"dark_mode\": false}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	loadedClassic, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig dark_mode=false: %v", err)
	}
	if loadedClassic.DarkMode || loadedClassic.DefaultColors.Background != "c17" || loadedClassic.DefaultColors.Comment != "c7" {
		t.Fatalf("expected classic defaults from explicit dark_mode=false, got DarkMode=%v background=%q comment=%q", loadedClassic.DarkMode, loadedClassic.DefaultColors.Background, loadedClassic.DefaultColors.Comment)
	}
	if err := os.WriteFile(cfgFile, []byte("{\"dark_mode\": true, \"default_colors\": {\"background\": \"black\", \"comment\": \"magenta\"}}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	loadedCustom, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig with custom colors: %v", err)
	}
	if !loadedCustom.DarkMode || loadedCustom.DefaultColors.Background != "black" || loadedCustom.DefaultColors.Comment != "magenta" {
		t.Fatalf("expected custom colors to survive explicit dark mode, got DarkMode=%v background=%q comment=%q", loadedCustom.DarkMode, loadedCustom.DefaultColors.Background, loadedCustom.DefaultColors.Comment)
	}

	resetTerm()
	resetUI()
	cfg = cloneConfig(loadedDark)
	openWin("")
	draw()
	if got := styleMeta[back[0].s].bg; got != 236 {
		t.Fatalf("expected dark mode menu bar bg 236, got %d", got)
	}
	if borderBg, innerBg := styleMeta[back[1*cols].s].bg, styleMeta[back[2*cols+2].s].bg; borderBg != 235 || innerBg != 235 {
		t.Fatalf("expected dark mode window bg 235 (border=%d inner=%d)", borderBg, innerBg)
	}
	for _, spec := range []string{
		darkTheme.desktop, darkTheme.bar, darkTheme.barKey, darkTheme.menuSel,
		darkTheme.menuBox, darkTheme.menuBorder, darkTheme.tabBar, darkTheme.tabActive,
		darkTheme.tabDirty, darkTheme.msgBar, darkTheme.panelFill, darkTheme.panelBorder,
		darkTheme.panelClose, darkTheme.panelHint, darkTheme.btn, darkTheme.btnDef,
		darkTheme.btnShadow, darkTheme.input,
		darkTheme.inputArrow, darkTheme.listItem, darkTheme.listSel, darkTheme.listSelBlur,
		darkTheme.hdr, darkTheme.hdrActive, darkTheme.winBorder, darkTheme.winBorderHot,
		darkTheme.winIconHot, darkTheme.winDrag, darkTheme.gutter, darkTheme.editorSel,
	} {
		if strings.Contains(spec, "blue") || strings.Contains(spec, "cyan") || strings.Contains(spec, "c24") && !strings.Contains(spec, "c244") && !strings.Contains(spec, "c245") && !strings.Contains(spec, "c246") && !strings.Contains(spec, "c248") {
			t.Fatalf("darkTheme should not contain blue/cyan/c24, found %q", spec)
		}
	}
	if tabBg := styleMeta[back[(rows-2)*cols+1].s].bg; tabBg != 255 {
		t.Fatalf("expected dark mode active tab bg 255 (bright white), got %d", tabBg)
	}

	// Options -> Dark mode menu item exists and toggling switches between themes.
	hasDarkMenu := false
	for _, it := range mi[3] {
		if it.action == "toggledark" && it.label == "Dark mode" {
			hasDarkMenu = true
		}
	}
	if !hasDarkMenu {
		t.Fatal("expected 'Dark mode' item in Options menu")
	}
	cfg = cloneConfig(loadedCustom)
	act("toggledark")
	if cfg.DarkMode {
		t.Fatal("expected DarkMode=false after toggledark")
	}
	if cfg.DefaultColors.Background != "black" || cfg.DefaultColors.Comment != "magenta" {
		t.Fatalf("expected custom colors to be preserved after toggling, got background=%q comment=%q", cfg.DefaultColors.Background, cfg.DefaultColors.Comment)
	}
	act("toggledark")
	if !cfg.DarkMode || cfg.DefaultColors.Background != "black" || cfg.DefaultColors.Comment != "magenta" {
		t.Fatalf("expected custom colors to survive toggling back, got DarkMode=%v background=%q comment=%q", cfg.DarkMode, cfg.DefaultColors.Background, cfg.DefaultColors.Comment)
	}

	// End-to-end: F12 toggles Dark Mode on from the classic default and persists it.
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
	if !reloaded.DarkMode {
		t.Fatal("expected dark_mode=true to be persisted after F12 + d + Enter")
	}
	if reloaded.DefaultColors.Background != "c235" || reloaded.DefaultColors.Comment != "c246" {
		t.Fatalf("expected dark colors persisted after F12 toggle, got background=%q comment=%q", reloaded.DefaultColors.Background, reloaded.DefaultColors.Comment)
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

	var foundNewFile, foundSaveAs bool
	for _, it := range mi[0] {
		if it.action == "browse" || strings.Contains(it.label, "Browse") {
			t.Fatalf("unexpected browse item in File menu: %+v", it)
		}
		if it.action == "new" && it.label == "New file" {
			foundNewFile = true
		}
		if it.action == "writeout" && it.label == "Save as..." {
			foundSaveAs = true
		}
	}
	if !foundNewFile || !foundSaveAs {
		t.Fatalf("expected File menu labels 'New file' and 'Save as...', got %+v", mi[0])
	}

	var checkedBar, checkedDropdown, sawSaveAs, sawBrowse, sawOptions bool
	afterFlush = func() {
		// Check top menu bar "File" at MX[0]..MX[0]+5 has uniform style on 'F' and 'i'
		if back[MX[0]+1].r == 'F' && back[MX[0]+2].r == 'i' {
			checkedBar = true
			if back[MX[0]+1].s != back[MX[0]+2].s {
				t.Errorf("expected uniform style across menu bar label 'File', got F=%d i=%d", back[MX[0]+1].s, back[MX[0]+2].s)
			}
		}
		// When File dropdown is open (row 2 has "New file"), verify 'N' and 'e' share the same style
		row2 := scr(2)
		if c0 := runeIdx(row2, "New file"); c0 >= 0 {
			checkedDropdown = true
			if back[2*cols+c0].s != back[2*cols+c0+1].s {
				t.Errorf("expected uniform style across dropdown label 'New file', got N=%d e=%d", back[2*cols+c0].s, back[2*cols+c0+1].s)
			}
		}
		for r := 0; r < rows; r++ {
			line := scr(r)
			if strings.Contains(line, "Save as...") {
				sawSaveAs = true
			}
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
	if !checkedBar || !checkedDropdown || !sawSaveAs {
		t.Fatalf("did not observe menu bar (%v), 'New file' dropdown (%v), and 'Save as...' (%v)", checkedBar, checkedDropdown, sawSaveAs)
	}
	if sawBrowse {
		t.Fatal("File menu should not display Browse directory...")
	}
	if !sawOptions {
		t.Fatal("expected Alt-O to open Options menu")
	}
}

func TestMenuLabelsAndStylesAcrossThemes(t *testing.T) {
	for _, tc := range []struct {
		name string
		dark bool
	}{
		{"dark", true},
		{"classic", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmp := t.TempDir()
			configFile := filepath.Join(tmp, ".nanoy")
			darkMode := "false"
			if tc.dark {
				darkMode = "true"
			}
			if err := os.WriteFile(configFile, []byte(`{"dark_mode":`+darkMode+`}`), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Setenv("NANOY_CONFIG", configFile)

			seenMenus := make([]bool, len(mn))
			selectedRows := make([][]int, len(mn))
			checkText := func(row, col int, text string, wantStyle uint32, what string) {
				for i := 0; i < runeLen(text); i++ {
					cell := back[row*cols+col+i]
					if got := string(cell.r); got != runeAt(text, i) {
						t.Errorf("%s character %d = %q, want %q", what, i, got, runeAt(text, i))
					}
					if cell.s != wantStyle {
						t.Errorf("%s character %d has style %d, want uniform style %d", what, i, cell.s, wantStyle)
					}
				}
			}

			previousAfterFlush := afterFlush
			afterFlush = func() {
				if MO < 0 {
					return
				}
				menuIndex := MO
				seenMenus[menuIndex] = true
				th := curTheme()
				barStyle := style(th.bar)
				selectedStyle := style(th.menuSel)
				boxStyle := style(th.menuBox)
				if selectedStyle == boxStyle {
					t.Errorf("%s theme uses the same style for selected and unselected menu rows", tc.name)
				}
				for i, title := range mn {
					wantStyle := barStyle
					if i == menuIndex {
						wantStyle = selectedStyle
					}
					checkText(0, MX[i]+1, title, wantStyle, "menu title "+title)
				}

				items := mi[menuIndex]
				menuWidth := 0
				for _, it := range items {
					menuWidth = max(menuWidth, runeLen(mlabel(it))+runeLen(it.key))
				}
				menuWidth += 8
				menuCol := min(MX[menuIndex], cols-menuWidth-2)
				menuCol = max(0, menuCol)
				selectedIndex := -1
				for i, it := range items {
					if it.label == "-" {
						continue
					}
					label := mlabel(it)
					row := i + 2
					labelCol := menuCol + 3
					rowStyle := back[row*cols+labelCol].s
					if rowStyle == selectedStyle {
						if selectedIndex >= 0 {
							t.Errorf("%s menu has multiple selected rows", mn[menuIndex])
						}
						selectedIndex = i
					} else if rowStyle != boxStyle {
						t.Errorf("%s menu row %q has unexpected style %d", mn[menuIndex], label, rowStyle)
					}
					checkText(row, labelCol, label, rowStyle, mn[menuIndex]+" label "+label)
					if it.key != "" {
						keyCol := menuCol + menuWidth - runeLen(it.key) - 3
						checkText(row, keyCol, it.key, rowStyle, mn[menuIndex]+" shortcut "+it.key)
					}
					if it.action == "toggledark" || it.action == "togglesyn" || it.action == "toggleln" {
						wantMarker := "[ ]"
						checked := it.action == "toggledark" && isDarkMode() ||
							it.action == "togglesyn" && cfg != nil && cfg.SyntaxEnabled ||
							it.action == "toggleln" && cfg != nil && cfg.LineNumbers
						if checked {
							wantMarker = "[x]"
						}
						if runeSlice(label, 0, 3) != wantMarker {
							t.Errorf("%s checkbox label = %q, want marker %q", it.action, label, wantMarker)
						}
					}
				}
				if selectedIndex < 0 {
					t.Errorf("%s menu has no selected row", mn[menuIndex])
				} else {
					selectedRows[menuIndex] = append(selectedRows[menuIndex], selectedIndex)
				}
			}
			defer func() { afterFlush = previousAfterFlush }()

			keysIn := []string{"\x1b[21~"}
			for menuIndex, items := range mi {
				selectable := 0
				for _, it := range items {
					if it.label != "-" {
						selectable++
					}
				}
				for i := 1; i < selectable; i++ {
					keysIn = append(keysIn, "\x1b[B")
				}
				if menuIndex < len(mi)-1 {
					keysIn = append(keysIn, "\x1b[C")
				}
			}
			keysIn = append(keysIn, "\x1b", "\x11")
			_, code := runNanoy(t, strings.Join(keysIn, "\x00"))
			if code != 0 {
				t.Fatalf("exit code %d", code)
			}

			for menuIndex, items := range mi {
				if !seenMenus[menuIndex] {
					t.Errorf("did not observe %s menu", mn[menuIndex])
				}
				var wantSelection []int
				selected := 0
				wantSelection = append(wantSelection, selected)
				for i := 1; i < len(selectedRows[menuIndex]); i++ {
					for {
						selected = (selected + 1) % len(items)
						if items[selected].label != "-" {
							break
						}
					}
					wantSelection = append(wantSelection, selected)
				}
				gotSelection := selectedRows[menuIndex]
				if len(gotSelection) != len(wantSelection) {
					t.Errorf("%s selected-row observations = %v, want %v", mn[menuIndex], gotSelection, wantSelection)
					continue
				}
				for i := range wantSelection {
					if gotSelection[i] != wantSelection[i] {
						t.Errorf("%s selected row at step %d = %d, want %d (sequence %v)", mn[menuIndex], i, gotSelection[i], wantSelection[i], gotSelection)
					}
				}
			}
		})
	}
}

func TestMenuMnemonicSelectionCaseInsensitive(t *testing.T) {
	for _, key := range []string{"n", "N"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv("NANOY_CONFIG", filepath.Join(t.TempDir(), ".nanoy"))
			previousIn, previousOut := in, out
			resetTerm()
			resetUI()
			in = &chunkReader{c: []string{key}}
			out = &bytes.Buffer{}
			defer func() {
				in, out = previousIn, previousOut
			}()
			if got := domenu(0); got != "new" {
				t.Fatalf("mnemonic %q selected action %q, want %q", key, got, "new")
			}
		})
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

	// Edit menu should advertise C-n for Find next and C-f for Find...
	foundNext, foundFind := false, false
	for _, it := range mi[1] {
		if it.action == "findnext" {
			foundNext = true
			if it.key != "C-n" {
				t.Fatalf("expected Edit -> Find next shortcut 'C-n', got %q", it.key)
			}
		}
		if it.action == "search" {
			foundFind = true
			if it.key != "C-f" {
				t.Fatalf("expected Edit -> Find... shortcut 'C-f', got %q", it.key)
			}
		}
	}
	if !foundNext || !foundFind {
		t.Fatalf("missing find items in Edit menu: next=%v find=%v", foundNext, foundFind)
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
	// 1. Ctrl-F -> "target" -> Enter (selects on line 1, cursor col 13), Alt-C
	// 2. Ctrl-N (line 2, col 12), Alt-C
	// 3. Esc then 'w' in separate reads (line 3, col 13), Alt-C
	// 4. Alt-W (wraps to line 1, col 13), Alt-C
	// 5. Alt-P (Find Previous wraps back to line 3, col 13), Alt-C
	// 6. Alt-W (wraps to line 1) -> Esc then Esc then 'w' (cancels Esc prefix and replaces selection with 'w'), Alt-C
	// 7. Ctrl-Z (undo replacement so buffer is clean), Ctrl-Q
	seq := strings.Join([]string{
		"\x06", "target", "\r", "\x1bc",
		"\x0e", "\x1bc",
		"\x1b", "w", "\x1bc",
		"\x1bw", "\x1bc",
		"\x1bp", "\x1bc",
		"\x1bw", "\x1b", "\x1b", "w", "\x1bc",
		"\x1a", "\x11",
	}, "\x00")
	_, code := runNanoy(t, seq, f)
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}

	wantLines := []string{"line 1/4, col 13", "line 2/4, col 12", "line 3/4, col 13", "line 1/4, col 13", "line 3/4, col 13", "line 1/4, col 8"}
	if len(posMsgs) != len(wantLines) {
		t.Fatalf("expected %d position messages, got %d: %q", len(wantLines), len(posMsgs), posMsgs)
	}
	for i, w := range wantLines {
		if !strings.Contains(posMsgs[i], w) {
			t.Fatalf("step %d: expected %q in %q", i, w, posMsgs[i])
		}
	}
}

func TestWindowsNotepadEditEndToEnd(t *testing.T) {
	tmp := t.TempDir()
	configFile := filepath.Join(tmp, ".nanoy")
	t.Setenv("NANOY_CONFIG", configFile)
	if err := os.WriteFile(configFile, []byte(`{"dark_mode":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	f1 := filepath.Join(tmp, "doc.txt")
	f2 := filepath.Join(tmp, "other.txt")
	if err := os.WriteFile(f1, []byte("hello world\nsecond line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("keep open\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Verify Edit menu matches Windows Notepad actions & keyboard commands
	wantEdit := []struct {
		label, action, key string
	}{
		{"Undo", "undo", "C-z"},
		{"Redo", "redo", "C-y"},
		{"Cut", "cut", "C-x"},
		{"Copy", "copy", "C-c"},
		{"Paste", "paste", "C-v"},
		{"Delete", "delete", "Del"},
		{"Find...", "search", "C-f"},
		{"Find next", "findnext", "C-n"},
		{"Find previous", "findprev", "S-F8"},
		{"Replace...", "replace", "C-h"},
		{"Go To...", "goto", "C-g"},
		{"Select all", "selectall", "C-a"},
		{"Time/Date", "timedate", ""},
	}
	var gotEdit []menuItem
	for _, it := range mi[1] {
		if it.label != "-" {
			gotEdit = append(gotEdit, it)
		}
	}
	if len(gotEdit) != len(wantEdit) {
		t.Fatalf("Edit menu item count = %d, want %d (%+v)", len(gotEdit), len(wantEdit), gotEdit)
	}
	for i, w := range wantEdit {
		if gotEdit[i].label != w.label || gotEdit[i].action != w.action || gotEdit[i].key != w.key {
			t.Fatalf("Edit menu[%d] = %+v, want %+v", i, gotEdit[i], w)
		}
	}

	// Verify File -> Close window shows C-w
	var closeKey string
	for _, it := range mi[0] {
		if it.action == "close" {
			closeKey = it.key
		}
	}
	if closeKey != "C-w" {
		t.Fatalf("expected File -> Close window shortcut 'C-w', got %q", closeKey)
	}

	// Capture selection highlight color (dark mode editorSel bg = 255) and Replace dialog
	var sawSelHighlight, sawReplaceDialog bool
	afterFlush = func() {
		// In zoomed doc.txt, row 2 col 1..5 is "hello"
		if back[2*cols+1].r == 'h' && back[2*cols+5].r == 'o' && styleMeta[back[2*cols+1].s].bg == 255 && styleMeta[back[2*cols+6].s].bg == 235 {
			sawSelHighlight = true
		}
		for r := 0; r+3 < rows; r++ {
			if strings.Contains(scr(r), "Replace") && strings.Contains(scr(r+3), "Replace with:") {
				sawReplaceDialog = true
			}
		}
	}
	defer func() {
		afterFlush = nil
	}()

	// Sequence on f1:
	// 1. Shift+Right x5 (select "hello")
	// 2. Ctrl-C (copy), End, Ctrl-V (paste -> "hello worldhello")
	// 3. Ctrl-Z (undo -> "hello world"), Ctrl-Y (redo -> "hello worldhello")
	// 4. Ctrl-H (Replace dialog) -> "hello" -> Tab -> "hi" -> Tab (Match case) -> Tab (Find Next) -> Tab (Replace) -> Tab (Replace All) -> Enter -> Esc
	//    ("hi worldhi")
	// 5. Ctrl-G -> "2" -> Enter (line 2), "!" -> "second line" becomes "!second line"
	// 6. Ctrl-S (save f1), Ctrl-Q (quit)
	sr := "\x1b[1;2C"
	seq := strings.Join([]string{
		sr, sr, sr, sr, sr,
		"\x03", "\x1b[F", "\x16",
		"\x1a", "\x19",
		"\x08", "hello", "\t", "hi", "\t", "\t", "\t", "\t", "\r", "\x1b",
		"\x07", "2", "\r", "!",
		"\x13", "\x11",
	}, "\x00")
	_, code := runNanoy(t, seq, f1)
	if code != 0 {
		t.Fatalf("Notepad edit e2e exit code %d", code)
	}
	if !sawSelHighlight {
		t.Fatal("expected Shift+Right selection to render with editorSel background 255")
	}
	if !sawReplaceDialog {
		t.Fatal("expected Ctrl-H to open Replace dialog")
	}
	got, err := os.ReadFile(f1)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hi worldhi\n!second line\n" {
		t.Fatalf("unexpected edited file content: %q", string(got))
	}

	// Test mouse drag selection + Delete + Ctrl-S + Ctrl-Q
	// Click at row 2 col 1 (1-based: x=2, y=3), drag to col 4 (x=5, y=3 -> "hi "), release, Del, Ctrl-S, Ctrl-Q
	seqMouse := strings.Join([]string{
		"\x1b[<0;2;3M", "\x1b[<32;5;3M", "\x1b[<0;5;3m",
		"\x1b[3~", "\x13", "\x11",
	}, "\x00")
	_, code = runNanoy(t, seqMouse, f1)
	if code != 0 {
		t.Fatalf("mouse drag selection exit code %d", code)
	}
	got, err = os.ReadFile(f1)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "worldhi\n!second line\n" {
		t.Fatalf("unexpected content after mouse drag selection + Del: %q", string(got))
	}

	// Test Ctrl-W closes active window without exiting when another window is open, then closes last window to exit
	seqClose := strings.Join([]string{"\x17", "\x17"}, "\x00")
	_, code = runNanoy(t, seqClose, f1, f2)
	if code != 0 {
		t.Fatalf("Ctrl-W close windows exit code %d", code)
	}
}

func TestButtonsNoHighlightAndDialogTabOrder(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, ".nanoy")
	t.Setenv("NANOY_CONFIG", cfgPath)

	// 1. drawbtn must render all characters of a button uniformly (no first-letter highlight) in Dark & Classic mode
	for _, dark := range []bool{true, false} {
		resetTerm()
		resetUI()
		cfg = loadBaseConfig()
		setDarkMode(cfg, dark)
		cols, rows = 80, 24
		ensure()
		drawbtn(4, 10, "OK", true)
		drawbtn(7, 10, "Cancel", false)
		// "  OK  ": 'O' at col 12, 'K' at col 13
		if back[4*cols+12].r != 'O' || back[4*cols+13].r != 'K' {
			t.Fatalf("unexpected OK cells: %q %q", back[4*cols+12].r, back[4*cols+13].r)
		}
		if back[4*cols+12].s != back[4*cols+13].s {
			t.Fatalf("dark=%v: expected uniform style on OK button, got O=%d K=%d", dark, back[4*cols+12].s, back[4*cols+13].s)
		}
		// "  Cancel  ": 'C' at col 12, 'a' at col 13
		if back[7*cols+12].r != 'C' || back[7*cols+13].r != 'a' {
			t.Fatalf("unexpected Cancel cells: %q %q", back[7*cols+12].r, back[7*cols+13].r)
		}
		if back[7*cols+12].s != back[7*cols+13].s {
			t.Fatalf("dark=%v: expected uniform style on Cancel button, got C=%d a=%d", dark, back[7*cols+12].s, back[7*cols+13].s)
		}
	}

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

	// 2. Write Out (Ctrl-O): Tab -> OK -> Tab -> Cancel (Enter cancels); Ctrl-O -> Tab -> Tab -> Shift-Tab (OK, Enter saves)
	// Also verify rendered OK/Cancel button styles on screen during Write Out
	var checkedWriteOutBtns bool
	afterFlush = func() {
		for r := 0; r < rows; r++ {
			line := scr(r)
			if oc := runeIdx(line, "  OK  "); oc >= 0 {
				if cc := runeIdx(line, "  Cancel  "); cc >= 0 {
					checkedWriteOutBtns = true
					if back[r*cols+oc+2].s != back[r*cols+oc+3].s {
						t.Errorf("Write Out OK button highlighted first letter: %d vs %d", back[r*cols+oc+2].s, back[r*cols+oc+3].s)
					}
					if back[r*cols+cc+2].s != back[r*cols+cc+3].s {
						t.Errorf("Write Out Cancel button highlighted first letter: %d vs %d", back[r*cols+cc+2].s, back[r*cols+cc+3].s)
					}
				}
			}
		}
	}
	defer func() {
		afterFlush = nil
	}()

	seqWriteOut := strings.Join([]string{
		"hello",
		"\x0f", "\x15", "should_not_save.txt", "\t", "\t", "\r",
		"\x0f", "\x15", "saved_via_tab.txt", "\t", "\t", "\x1b[Z", "\r",
		"\x11",
	}, "\x00")
	_, code := runNanoy(t, seqWriteOut)
	if code != 0 {
		t.Fatalf("Write Out Tab e2e exit code %d", code)
	}
	if !checkedWriteOutBtns {
		t.Fatal("did not observe Write Out OK/Cancel buttons during flush")
	}
	if _, err := os.Stat(filepath.Join(tmp, "should_not_save.txt")); !os.IsNotExist(err) {
		t.Fatalf("Tab to Cancel + Enter should not save should_not_save.txt (err=%v)", err)
	}
	got, err := os.ReadFile(filepath.Join(tmp, "saved_via_tab.txt"))
	if err != nil {
		t.Fatalf("expected saved_via_tab.txt to be written: %v", err)
	}
	if string(got) != "hello" {
		t.Fatalf("unexpected saved_via_tab.txt content: %q", string(got))
	}

	// 3. Confirm (ynCancel) Tab/Shift-Tab: Ctrl-W -> Tab -> Tab (Cancel) -> Enter stays open;
	//    then Ctrl-W -> Tab -> Tab -> Shift-Tab (No) -> Enter discards & exits
	// 4. Open File (F6) Tab/Shift-Tab: F6 -> Tab (Open) -> Tab (Cancel) -> Enter closes dialog cleanly
	// 5. Syntax Colors (F12) Tab/Shift-Tab: F12 -> d -> Tab x5 (Save,+Ext,Reset Ext,Reset All,Cancel) -> Enter cancels without saving
	target := filepath.Join(tmp, "saved_via_tab.txt")
	seqDialogs := strings.Join([]string{
		// Open File (F6): File name -> Tab (Open) -> Tab (Cancel) -> Enter
		"\x1b[17~", "\t", "\t", "\r",
		// Syntax Colors (F12): toggle dark mode, Tab x5 to Cancel -> Enter
		"\x1b[24~", "d", "\t", "\t", "\t", "\t", "\t", "\r",
		// Modify buffer, then Ctrl-W Confirm -> Tab -> Tab (Cancel) -> Enter (stays open)
		"!", "\x17", "\t", "\t", "\r",
		// Ctrl-W Confirm -> Tab -> Tab -> Shift-Tab (No) -> Enter (discards & closes last window)
		"\x17", "\t", "\t", "\x1b[Z", "\r",
	}, "\x00")
	_, code = runNanoy(t, seqDialogs, target)
	if code != 0 {
		t.Fatalf("dialogs Tab/Shift-Tab exit code %d", code)
	}
	gotAfter, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotAfter) != "hello" {
		t.Fatalf("expected Confirm No to discard '!', got %q", string(gotAfter))
	}
	if _, err := os.Stat(cfgPath); !os.IsNotExist(err) {
		t.Fatalf("expected F12 Cancel via Tab not to write %s (err=%v)", cfgPath, err)
	}
}

func TestButtonPressMovesOverShadow(t *testing.T) {
	t.Setenv("NANOY_CONFIG", filepath.Join(t.TempDir(), ".nanoy"))
	oo, od := out, pressDelay
	out, pressDelay = &bytes.Buffer{}, 0
	defer func() { out, pressDelay = oo, od }()

	for _, dark := range []bool{false, true} {
		resetTerm()
		resetUI()
		cfg = loadBaseConfig()
		setDarkMode(cfg, dark)
		cols, rows = 80, 24
		ensure()
		panel(2, 5, 8, 40, "T")
		bw := drawbtn(4, 10, "OK", true)
		if len(btnReg) != 1 {
			t.Fatalf("dark=%v: expected 1 registered button, got %d", dark, len(btnReg))
		}
		if back[4*cols+12].r != 'O' || back[4*cols+10+bw].r != '▄' || back[5*cols+11].r != '▀' {
			t.Fatalf("dark=%v: unexpected unpressed button rendering", dark)
		}
		fillSt := back[3*cols+10].s

		pressBtnAt(4, 11)

		if back[4*cols+13].r != 'O' || back[4*cols+14].r != 'K' {
			t.Fatalf("dark=%v: label did not move right by one: %q %q", dark, back[4*cols+13].r, back[4*cols+14].r)
		}
		if back[4*cols+10].r != ' ' || back[4*cols+10].s != fillSt {
			t.Fatalf("dark=%v: original left cell not restored to panel fill", dark)
		}
		if back[4*cols+10+bw].r == '▄' {
			t.Fatalf("dark=%v: right shadow still visible after press", dark)
		}
		for i := 0; i < bw; i++ {
			if back[5*cols+11+i].r != ' ' || back[5*cols+11+i].s != fillSt {
				t.Fatalf("dark=%v: bottom shadow cell %d not cleared", dark, i)
			}
		}
		if back[4*cols+10+bw].s != back[4*cols+11].s {
			t.Fatalf("dark=%v: pressed face should extend over former shadow column", dark)
		}
	}

	// A press from the keyboard hits the default button; a stale position is a no-op.
	resetTerm()
	resetUI()
	cols, rows = 80, 24
	ensure()
	panel(2, 5, 8, 40, "T")
	drawbtn(4, 10, "OK", false)
	drawbtn(4, 20, "Cancel", true)
	pressDefBtn()
	if back[4*cols+23].r != 'C' || back[4*cols+12].r != 'O' {
		t.Fatalf("pressDefBtn should move only the default button: %q %q", back[4*cols+23].r, back[4*cols+12].r)
	}
	pressBtnAt(10, 10)
}

func TestMouseClickShowsPressedButton(t *testing.T) {
	t.Setenv("NANOY_CONFIG", filepath.Join(t.TempDir(), ".nanoy"))
	od := pressDelay
	pressDelay = 0
	defer func() { pressDelay = od }()

	// Quit confirmation on 80x24: panel at row 9, col 18; buttons on row 13 from col 24.
	const btnRow, btnCol = 13, 24
	sawIdle, sawPressed := false, false
	oa := afterFlush
	afterFlush = func() {
		if !strings.Contains(scr(9), "Confirm") {
			return
		}
		switch back[btnRow*cols+btnCol+2].r {
		case 'Y':
			sawIdle = true
		case ' ':
			if back[btnRow*cols+btnCol+3].r == 'Y' {
				sawPressed = true
			}
		}
	}
	defer func() { afterFlush = oa }()

	click := fmt.Sprintf("\x1b[<0;%d;%dM", btnCol+4, btnRow+1)
	_, code := runNanoy(t, strings.Join([]string{"x", "\x11", click}, "\x00"))
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	if !sawIdle {
		t.Fatal("never saw the unpressed Yes button")
	}
	if !sawPressed {
		t.Fatal("mouse click on Yes did not render the pressed button")
	}
}

func TestDecodeShiftKeyVariants(t *testing.T) {
	cases := []struct {
		raw  []byte
		want []string
	}{
		{[]byte("\x1b[1;2:1B"), []string{"shift-down"}},
		{[]byte("\x1b[1;2:2F"), []string{"shift-end"}},
		{[]byte("\x1b[1;2:3H"), nil},
		{[]byte("\x1b[1;66H"), []string{"shift-home"}},
		{[]byte("\x1b[1;130F"), []string{"shift-end"}},
		{[]byte("\x1b[5;66~"), []string{"shift-pgup"}},
		{[]byte("\x1bO2B"), []string{"shift-down"}},
		{[]byte("\x1bO2H"), []string{"shift-home"}},
		{[]byte("\x1bO2F"), []string{"shift-end"}},
		{[]byte("\x1b[2B"), []string{"shift-down"}},
		{[]byte("\x1b[2H"), []string{"shift-home"}},
		{[]byte("\x1b[2F"), []string{"shift-end"}},
		{[]byte("\x1b[a\x1b[b\x1b[c\x1b[d"), []string{"shift-up", "shift-down", "shift-right", "shift-left"}},
		{[]byte("\x1b[7$\x1b[8$\x1b[5$\x1b[6$\x1b[3$"), []string{"shift-home", "shift-end", "shift-pgup", "shift-pgdn", "shift-del"}},
		{[]byte("\x1b[27;2;13~\x1b[13;2u\x1b[127;2u"), []string{"shift-enter", "shift-enter", "shift-bs"}},
		{[]byte{0}, []string{"ctrl-space"}},
	}
	for _, tc := range cases {
		got := decode(tc.raw)
		if len(got) != len(tc.want) {
			t.Fatalf("decode(%q) = %q, want %q", tc.raw, got, tc.want)
		}
		for i := range tc.want {
			if got[i] != tc.want[i] {
				t.Fatalf("decode(%q)[%d] = %q, want %q", tc.raw, i, got[i], tc.want[i])
			}
		}
	}
}

func TestMarkSelectionModeUnitAndEndToEnd(t *testing.T) {
	t.Setenv("NANOY_CONFIG", filepath.Join(t.TempDir(), ".nanoy"))
	resetTerm()
	resetUI()
	cfg = loadBaseConfig()

	v := openWin("")
	v.lines = []string{"alpha beta", "gamma delta", "omega"}
	v.row, v.col = 0, 0

	// Toggle mark on with Ctrl-Space, select to end with unshifted End, then down with unshifted Down
	handleEditorKey("ctrl-space")
	if MSG != "Mark Set" {
		t.Fatalf("expected 'Mark Set', got %q", MSG)
	}
	handleEditorKey("end")
	if got := selectedText(v); got != "alpha beta" {
		t.Fatalf("after mark+End selectedText = %q, want %q", got, "alpha beta")
	}
	handleEditorKey("down")
	if got := selectedText(v); got != "alpha beta\ngamma delt" {
		t.Fatalf("after mark+End+Down selectedText = %q, want %q", got, "alpha beta\ngamma delt")
	}
	// Toggle mark off with Ctrl-Space clears selection
	handleEditorKey("ctrl-space")
	if MSG != "Mark Unset" || hasSelection(v) {
		t.Fatalf("expected Mark Unset and cleared selection, got MSG=%q hasSel=%v", MSG, hasSelection(v))
	}

	// End-to-end with Esc+'a' (macOS Meta fallback), unshifted End/Down/Home, Copy/Paste, and Shift+Del
	f := filepath.Join(t.TempDir(), "mark.txt")
	if err := os.WriteFile(f, []byte("first line\nsecond line\nthird line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	seq := strings.Join([]string{
		"\x1b", "a", "\x1b[F", "\x03", // Esc+a (mark on), End, Ctrl-C (copies "first line", ends mark mode)
		"\x1b[B", "\x1b[H", "\x16", // Down, Home, Ctrl-V (pastes "first line" at start of line 2)
		"\x1ba", "\x1b[B", "\x1b[F", "\x1b[3;2~", // Alt-A (mark on), Down, End, Shift+Del
		"\x13", "\x11", // Ctrl-S, Ctrl-Q
	}, "\x00")
	_, code := runNanoy(t, seq, f)
	if code != 0 {
		t.Fatalf("mark mode e2e exit code %d", code)
	}
	gotBytes, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	want := "first line\nfirst line\n"
	if string(gotBytes) != want {
		t.Fatalf("unexpected file content after mark selection & Shift+Del: %q, want %q", string(gotBytes), want)
	}
}

func TestShiftEndHomeDownSelectionHighlight(t *testing.T) {
	t.Setenv("NANOY_CONFIG", filepath.Join(t.TempDir(), ".nanoy"))
	f := filepath.Join(t.TempDir(), "sel.txt")
	if err := os.WriteFile(f, []byte("line one\nline two\nline three\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var sawLineOneEnd, sawMultiLine bool
	oa := afterFlush
	afterFlush = func() {
		// Zoomed classic mode: editorSel bg is 7 (c7), normal bg is 17 (c17).
		// Row 2 col 1..8 is "line one", row 3 col 1..8 is "line two".
		if scr(2) != "" && back[2*cols+1].r == 'l' && back[2*cols+8].r == 'e' &&
			styleMeta[back[2*cols+1].s].bg == 7 && styleMeta[back[2*cols+8].s].bg == 7 {
			sawLineOneEnd = true
		}
		if back[2*cols+1].r == 'l' && back[3*cols+4].r == 'e' &&
			styleMeta[back[2*cols+1].s].bg == 7 && styleMeta[back[3*cols+4].s].bg == 7 {
			sawMultiLine = true
		}
	}
	defer func() { afterFlush = oa }()

	// 1. Shift+End (\x1b[1;2F) selects "line one", Shift+Home (\x1b[1;2H) returns to col 0 (clears sel),
	// 2. Shift+Down (\x1b[1;2B) + Shift+End (\x1bO2F) selects "line one\nline two", Ctrl-X cuts it,
	// 3. Ctrl-S saves, Ctrl-Q quits.
	seq := strings.Join([]string{
		"\x1b[1;2F", "\x1b[1;2H",
		"\x1b[1;2:1B", "\x1bO2F",
		"\x18", "\x13", "\x11",
	}, "\x00")
	_, code := runNanoy(t, seq, f)
	if code != 0 {
		t.Fatalf("shift selection e2e exit code %d", code)
	}
	if !sawLineOneEnd {
		t.Fatal("expected Shift+End to highlight 'line one' with editorSel background")
	}
	if !sawMultiLine {
		t.Fatal("expected Shift+Down + Shift+End to highlight across lines")
	}
	got, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "\nline three\n" {
		t.Fatalf("unexpected file content after Shift+Down+End + Ctrl-X: %q", string(got))
	}
}

func TestMacOSHostShiftPromotesTerminalAppKeys(t *testing.T) {
	t.Setenv("NANOY_CONFIG", filepath.Join(t.TempDir(), ".nanoy"))
	f := filepath.Join(t.TempDir(), "termapp.txt")
	if err := os.WriteFile(f, []byte("hello world\nsecond line\nthird line\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Simulate macOS HID Shift key held down while Terminal.app sends:
	// - \x1b[F (unshifted End, with Shift held -> shift-end? No, first move to End unshifted, then hold Shift!)
	// Wait: use per-read shift state so first chunk moves cursor to End without Shift,
	// then Shift is held for Shift+Left (\x1b[1;2D) x5 + unshifted Down (\x1b[B) + unshifted End (\x1b[F),
	// then Shift is released for Ctrl-X, Ctrl-S, Ctrl-Q.
	shiftStates := []bool{
		false, // \x1b[F -> plain End (moves to col 11 on line 0)
		true,  // \x1b[1;2D x5 -> Shift+Left x5 (selects "world", cursor at (0,6), anchor at (0,11))
		true,  // \x1b[B -> Terminal.app unshifted Down while Shift held -> must become shift-down!
		true,  // \x1b[F -> Terminal.app unshifted End while Shift held -> must become shift-end!
		false, // \x18 -> Ctrl-X (cuts "\nsecond line")
		false, // \x13 -> Ctrl-S
		false, // \x11 -> Ctrl-Q
	}
	idx := 0
	prevModFn := hostModFn
	hostModFn = func() (bool, bool) {
		if idx < len(shiftStates) {
			s := shiftStates[idx]
			idx++
			return s, false
		}
		return false, false
	}
	defer func() { hostModFn = prevModFn }()

	sl := "\x1b[1;2D"
	seq := strings.Join([]string{
		"\x1b[F",
		sl + sl + sl + sl + sl,
		"\x1b[B",
		"\x1b[F",
		"\x18", "\x13", "\x11",
	}, "\x00")
	_, code := runNanoy(t, seq, f)
	if code != 0 {
		t.Fatalf("macOS host shift e2e exit code %d", code)
	}
	got, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	// Anchor was (0, 11) (end of "hello world"); Shift+Left x5 moved cursor to (0, 6);
	// Shift+Down moved cursor to (1, 6); Shift+End moved cursor to (1, 11) (end of "second line").
	// Cutting (0, 11)..(1, 11) removes "\nsecond line", leaving "hello world\nthird line\n".
	want := "hello world\nthird line\n"
	if string(got) != want {
		t.Fatalf("file after Shift+Left then Shift+Down+End cut = %q, want %q", string(got), want)
	}

	// Also verify live hostKeyModifiers() call is safe and non-panicking.
	_, _ = hostKeyModifiers()
}

func TestDiskChangedDetectsExternalWriteAndReload(t *testing.T) {
	t.Setenv("NANOY_CONFIG", filepath.Join(t.TempDir(), ".nanoy"))
	resetTerm()
	resetUI()
	path := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(path, []byte("one\ntwo"), 0o644); err != nil {
		t.Fatal(err)
	}
	v := openWin(path)
	if diskChanged(v) {
		t.Fatal("freshly loaded file must not be reported as changed")
	}
	v.lines[0] = "local edit"
	v.dirty = true
	if err := os.WriteFile(path, []byte("one\ntwo\nthree\nfour"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !diskChanged(v) {
		t.Fatal("external write should be detected")
	}
	reloadFromDisk(v)
	if v.dirty || strings.Join(v.lines, "\n") != "one\ntwo\nthree\nfour" {
		t.Fatalf("reload mismatch: dirty=%v lines=%q", v.dirty, v.lines)
	}
	if diskChanged(v) {
		t.Fatal("reload should refresh the disk stamp")
	}
	v.lines[0] = "mine"
	if !saveBuffer(v, path) {
		t.Fatal("save failed")
	}
	if diskChanged(v) {
		t.Fatal("our own save must not be reported as an external change")
	}
	if diskChanged(openWin("")) {
		t.Fatal("untitled window must never be reported as changed")
	}
}

// runDiskChangeScenario opens a file, types "x", modifies the file on disk
// behind the editor's back, then feeds the remaining keys.
func runDiskChangeScenario(t *testing.T, keys []string) (opened int, final string, dirty bool, code int) {
	t.Helper()
	t.Setenv("NANOY_CONFIG", filepath.Join(t.TempDir(), ".nanoy"))
	path := filepath.Join(t.TempDir(), "doc.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldCheck := diskCheckMS
	diskCheckMS = 0
	prevAfter := afterFlush
	defer func() { diskCheckMS = oldCheck; afterFlush = prevAfter }()

	modified, prevDialog := false, false
	afterFlush = func() {
		if !modified {
			modified = true
			if err := os.WriteFile(path, []byte("changed on disk!"), 0o644); err != nil {
				t.Error(err)
			}
			return
		}
		var sb strings.Builder
		for r := 0; r < rows; r++ {
			sb.WriteString(scr(r))
			sb.WriteString("\n")
		}
		hasDialog := strings.Contains(sb.String(), "modified on disk")
		if hasDialog && !prevDialog {
			opened++
			if !strings.Contains(sb.String(), "Discard your changes") {
				t.Errorf("dialog should mention discarding local changes:\n%s", sb.String())
			}
		}
		prevDialog = hasDialog
		if v := activeWin(); v != nil {
			final, dirty = strings.Join(v.lines, "\n"), v.dirty
		}
	}
	_, code = runNanoy(t, strings.Join(keys, "\x00"), path)
	return
}

func TestDiskChangeDialogReload(t *testing.T) {
	opened, final, dirty, code := runDiskChangeScenario(t, []string{"x", "r", "\x11"})
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	if opened != 1 {
		t.Fatalf("dialog should open exactly once, opened %d", opened)
	}
	if final != "changed on disk!" || dirty {
		t.Fatalf("reload should take disk content and clear dirty, got %q dirty=%v", final, dirty)
	}
}

func TestDiskChangeDialogKeep(t *testing.T) {
	opened, final, dirty, code := runDiskChangeScenario(t, []string{"x", "k", "\x11", "n"})
	if code != 0 {
		t.Fatalf("exit code %d", code)
	}
	if opened != 1 {
		t.Fatalf("dialog should open exactly once (no re-prompt after Keep), opened %d", opened)
	}
	if final != "xhello" || !dirty {
		t.Fatalf("keep should retain local edits and stay modified, got %q dirty=%v", final, dirty)
	}
}
