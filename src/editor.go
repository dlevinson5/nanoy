package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const maxUndo = 100

type undoSnap struct {
	lines []string
	row   int
	col   int
	dirty bool
}

type editorWin struct {
	id, n      int
	r, c, h, w int
	zm         bool
	sr         [4]int

	filename string
	lines    []string
	row, col int
	top, lft int
	dirty    bool

	hlValid int
	hlOut   []hlState
	undo    []undoSnap
}

var (
	CB string // shared cut/paste clipboard across windows
	Q  string // last search query
)

func winTitle(v *editorWin) string {
	nm := v.filename
	if nm == "" {
		nm = "untitled.txt"
	}
	return filepath.Base(nm)
}

func winDisplayTitle(v *editorWin) string {
	t := winTitle(v)
	if v.dirty {
		return t + " *"
	}
	return t
}

func gutterWidth(v *editorWin) int {
	if cfg == nil || !cfg.LineNumbers {
		return 0
	}
	d := len(fmt.Sprintf("%d", len(v.lines)))
	if d < 3 {
		d = 3
	}
	return d + 1
}

func innerDims(v *editorWin) (vh, vw int) {
	vh = max(1, v.h-2)
	vw = max(1, v.w-2-gutterWidth(v))
	return vh, vw
}

func ensureVisible(v *editorWin) {
	vh, vw := innerDims(v)
	if v.row < 0 {
		v.row = 0
	}
	if v.row >= len(v.lines) {
		v.row = len(v.lines) - 1
	}
	if v.row < v.top {
		v.top = v.row
	}
	if v.row >= v.top+vh {
		v.top = v.row - vh + 1
	}
	if v.top < 0 {
		v.top = 0
	}
	lineLen := runeLen(v.lines[v.row])
	if v.col > lineLen {
		v.col = lineLen
	}
	if v.col < 0 {
		v.col = 0
	}
	if v.col < v.lft {
		v.lft = v.col
	}
	if v.col >= v.lft+vw {
		v.lft = v.col - vw + 1
	}
	if v.lft < 0 {
		v.lft = 0
	}
}

func loadBuffer(path string) ([]string, string) {
	if path == "" {
		return []string{""}, ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{""}, "New File"
		}
		return []string{""}, fmt.Sprintf("Error reading %s: %v", path, err)
	}
	txt := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(txt, "\n")
	if len(lines) == 0 {
		lines = []string{""}
	}
	return lines, fmt.Sprintf("Read %d lines", len(lines))
}

func saveBuffer(v *editorWin, path string) bool {
	if path == "" {
		path = v.filename
	}
	if path == "" {
		path = "untitled.txt"
	}
	content := strings.Join(v.lines, "\n")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		say(fmt.Sprintf("Error: %v", err))
		return false
	}
	v.filename = path
	v.dirty = false
	v.hlValid = 0
	say(fmt.Sprintf("Wrote %d lines to %s", len(v.lines), path))
	return true
}

func invalidateHL(v *editorWin, fromLine int) {
	if fromLine < 0 {
		fromLine = 0
	}
	if fromLine < v.hlValid {
		v.hlValid = fromLine
	}
}

func lineRoles(v *editorWin, lineIdx int, lang string) []TokenRole {
	if lineIdx < 0 || lineIdx >= len(v.lines) {
		return nil
	}
	if len(v.hlOut) != len(v.lines) {
		old := v.hlOut
		v.hlOut = make([]hlState, len(v.lines))
		copy(v.hlOut, old)
		if v.hlValid > len(v.lines) {
			v.hlValid = len(v.lines)
		}
	}
	for i := v.hlValid; i < lineIdx; i++ {
		var st hlState
		if i > 0 {
			st = v.hlOut[i-1]
		}
		_, outSt := highlightLine(lang, v.lines[i], st)
		v.hlOut[i] = outSt
		v.hlValid = i + 1
	}
	var inSt hlState
	if lineIdx > 0 {
		inSt = v.hlOut[lineIdx-1]
	}
	roles, outSt := highlightLine(lang, v.lines[lineIdx], inSt)
	v.hlOut[lineIdx] = outSt
	if v.hlValid <= lineIdx {
		v.hlValid = lineIdx + 1
	}
	return roles
}

func pushUndo(v *editorWin) {
	cp := make([]string, len(v.lines))
	copy(cp, v.lines)
	v.undo = append(v.undo, undoSnap{
		lines: cp,
		row:   v.row,
		col:   v.col,
		dirty: v.dirty,
	})
	if len(v.undo) > maxUndo {
		v.undo = v.undo[len(v.undo)-maxUndo:]
	}
}

func popUndo(v *editorWin) {
	if len(v.undo) == 0 {
		say("Nothing to undo")
		return
	}
	snap := v.undo[len(v.undo)-1]
	v.undo = v.undo[:len(v.undo)-1]
	v.lines = snap.lines
	v.row = snap.row
	v.col = snap.col
	v.dirty = snap.dirty
	v.hlValid = 0
	ensureVisible(v)
	say("Undid last change")
}

func insertTextAtCursor(v *editorWin, txt string) {
	pushUndo(v)
	s := v.lines[v.row]
	v.lines[v.row] = runeSlice(s, 0, v.col) + txt + runeSlice(s, v.col)
	v.col += runeLen(txt)
	v.dirty = true
	invalidateHL(v, v.row)
	ensureVisible(v)
}

func insertTab(v *editorWin) {
	n := 4
	if cfg != nil && cfg.TabSize > 0 {
		n = cfg.TabSize
	}
	insertTextAtCursor(v, strings.Repeat(" ", n))
}

func splitLine(v *editorWin) {
	pushUndo(v)
	s := v.lines[v.row]
	left := runeSlice(s, 0, v.col)
	right := runeSlice(s, v.col)
	v.lines[v.row] = left
	nl := make([]string, len(v.lines)+1)
	copy(nl, v.lines[:v.row+1])
	nl[v.row+1] = right
	copy(nl[v.row+2:], v.lines[v.row+1:])
	v.lines = nl
	invalidateHL(v, v.row)
	v.row++
	v.col = 0
	v.dirty = true
	ensureVisible(v)
}

func backspace(v *editorWin) {
	s := v.lines[v.row]
	if v.col > 0 {
		pushUndo(v)
		v.lines[v.row] = runeSlice(s, 0, v.col-1) + runeSlice(s, v.col)
		v.col--
		v.dirty = true
		invalidateHL(v, v.row)
	} else if v.row > 0 {
		pushUndo(v)
		prevLen := runeLen(v.lines[v.row-1])
		v.lines[v.row-1] += s
		v.lines = append(v.lines[:v.row], v.lines[v.row+1:]...)
		v.row--
		v.col = prevLen
		v.dirty = true
		invalidateHL(v, v.row)
	}
	ensureVisible(v)
}

func deleteChar(v *editorWin) {
	s := v.lines[v.row]
	n := runeLen(s)
	if v.col < n {
		pushUndo(v)
		v.lines[v.row] = runeSlice(s, 0, v.col) + runeSlice(s, v.col+1)
		v.dirty = true
		invalidateHL(v, v.row)
	} else if v.row < len(v.lines)-1 {
		pushUndo(v)
		v.lines[v.row] = s + v.lines[v.row+1]
		v.lines = append(v.lines[:v.row+1], v.lines[v.row+2:]...)
		v.dirty = true
		invalidateHL(v, v.row)
	}
	ensureVisible(v)
}

func resetEditor() {
	CB = ""
	cbHasData = false
	Q = ""
}

func cutLine(v *editorWin) {
	pushUndo(v)
	CB = v.lines[v.row]
	cbHasData = true
	if len(v.lines) > 1 {
		v.lines = append(v.lines[:v.row], v.lines[v.row+1:]...)
		if v.row >= len(v.lines) {
			v.row = len(v.lines) - 1
		}
	} else {
		v.lines[0] = ""
	}
	v.col = 0
	v.dirty = true
	invalidateHL(v, v.row)
	ensureVisible(v)
}

func copyLine(v *editorWin) {
	CB = v.lines[v.row]
	cbHasData = true
	say(fmt.Sprintf("Copied line %d", v.row+1))
}

func pasteClipboard(v *editorWin) {
	if CB == "" {
		// In nano, cutting an empty line sets CB="" (non-nil); if CB is empty string, insert empty line only if desired,
		// or check non-empty? Let's allow pasting CB! Wait: track cbSet so empty-line cut pastes an empty line like nano.tok!
		if !cbHasData {
			say("Cut buffer is empty")
			return
		}
	}
	pushUndo(v)
	parts := strings.Split(strings.ReplaceAll(CB, "\r\n", "\n"), "\n")
	nl := make([]string, len(v.lines)+len(parts))
	copy(nl, v.lines[:v.row])
	copy(nl[v.row:], parts)
	copy(nl[v.row+len(parts):], v.lines[v.row:])
	v.lines = nl
	invalidateHL(v, v.row)
	v.row += len(parts)
	if v.row >= len(v.lines) {
		v.row = len(v.lines) - 1
	}
	v.dirty = true
	ensureVisible(v)
}

var cbHasData bool

func searchInWin(v *editorWin, query string) bool {
	if query == "" {
		return false
	}
	n := len(v.lines)
	for j := 0; j <= n; j++ {
		m := (v.row + j) % n
		st := 0
		if j == 0 {
			st = v.col + 1
		}
		tail := runeSlice(v.lines[m], st)
		if idx := runeIdx(tail, query); idx >= 0 {
			v.row = m
			v.col = st + idx
			ensureVisible(v)
			return true
		}
	}
	return false
}

func gotoLine(v *editorWin, line1 int) {
	if line1 < 1 {
		line1 = 1
	}
	if line1 > len(v.lines) {
		line1 = len(v.lines)
	}
	v.row = line1 - 1
	v.col = min(v.col, runeLen(v.lines[v.row]))
	ensureVisible(v)
}
