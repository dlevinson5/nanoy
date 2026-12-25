package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

const maxUndo = 100

type textPos struct {
	row, col int
}

type undoSnap struct {
	lines     []string
	row       int
	col       int
	dirty     bool
	selActive bool
	selR      int
	selC      int
	markMode  bool
}

// diskStamp records the on-disk state of a file when it was last loaded or
// saved so external modifications can be detected.
type diskStamp struct {
	tracked, exists bool
	mod             time.Time
	size            int64
}

func statDisk(path string) diskStamp {
	if path == "" {
		return diskStamp{}
	}
	fi, err := os.Stat(path)
	if err != nil {
		return diskStamp{tracked: true}
	}
	return diskStamp{tracked: true, exists: true, mod: fi.ModTime(), size: fi.Size()}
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
	disk     diskStamp

	selActive bool
	selR      int
	selC      int
	markMode  bool

	hlValid int
	hlOut   []hlState
	undo    []undoSnap
	redo    []undoSnap
}

var (
	CB        string // shared cut/copy/paste clipboard across windows
	cbHasData bool
	Q         string // last search query
	R         string // last replacement string
	matchCase bool   // case-sensitive Find/Replace toggle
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
	d := max(len(fmt.Sprintf("%d", len(v.lines))), 3)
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

// diskChanged reports whether the file backing v was created or modified on
// disk since it was last loaded or saved. Deleted files are not reported.
func diskChanged(v *editorWin) bool {
	if v == nil || !v.disk.tracked || v.filename == "" {
		return false
	}
	cur := statDisk(v.filename)
	if !cur.exists {
		return false
	}
	return !v.disk.exists || !cur.mod.Equal(v.disk.mod) || cur.size != v.disk.size
}

// reloadFromDisk discards the in-memory buffer of v and re-reads its file.
func reloadFromDisk(v *editorWin) {
	stamp := statDisk(v.filename)
	lines, status := loadBuffer(v.filename)
	v.lines = lines
	v.disk = stamp
	v.dirty = false
	v.selActive = false
	v.markMode = false
	v.undo = nil
	v.redo = nil
	v.hlValid = 0
	v.hlOut = nil
	if v.row >= len(v.lines) {
		v.row = len(v.lines) - 1
	}
	ensureVisible(v)
	if status != "" {
		say(status)
	}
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
	v.disk = statDisk(path)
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

func makeSnap(v *editorWin) undoSnap {
	cp := make([]string, len(v.lines))
	copy(cp, v.lines)
	return undoSnap{
		lines:     cp,
		row:       v.row,
		col:       v.col,
		dirty:     v.dirty,
		selActive: v.selActive,
		selR:      v.selR,
		selC:      v.selC,
	}
}

func restoreSnap(v *editorWin, snap undoSnap) {
	cp := make([]string, len(snap.lines))
	copy(cp, snap.lines)
	v.lines = cp
	v.row = snap.row
	v.col = snap.col
	v.dirty = snap.dirty
	v.selActive = snap.selActive
	v.selR = snap.selR
	v.selC = snap.selC
	v.markMode = false
	v.hlValid = 0
	ensureVisible(v)
}

func pushSnap(stack *[]undoSnap, s undoSnap) {
	*stack = append(*stack, s)
	if len(*stack) > maxUndo {
		*stack = (*stack)[len(*stack)-maxUndo:]
	}
}

func pushUndo(v *editorWin) {
	pushSnap(&v.undo, makeSnap(v))
	v.redo = nil
}

func stepHistory(v *editorWin, from, to *[]undoSnap, emptyMsg, okMsg string) {
	if len(*from) == 0 {
		say(emptyMsg)
		return
	}
	pushSnap(to, makeSnap(v))
	snap := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	restoreSnap(v, snap)
	say(okMsg)
}

func popUndo(v *editorWin) {
	stepHistory(v, &v.undo, &v.redo, "Nothing to undo", "Undid last change")
}

func popRedo(v *editorWin) {
	stepHistory(v, &v.redo, &v.undo, "Nothing to redo", "Redid change")
}

func clampPos(v *editorWin, r, c int) textPos {
	if len(v.lines) == 0 {
		return textPos{0, 0}
	}
	r = max(0, min(len(v.lines)-1, r))
	c = max(0, min(runeLen(v.lines[r]), c))
	return textPos{r, c}
}

func selectionBounds(v *editorWin) (start, end textPos, ok bool) {
	if v == nil || !v.selActive {
		return textPos{}, textPos{}, false
	}
	a := clampPos(v, v.selR, v.selC)
	b := clampPos(v, v.row, v.col)
	if a == b {
		return textPos{}, textPos{}, false
	}
	if a.row < b.row || (a.row == b.row && a.col < b.col) {
		return a, b, true
	}
	return b, a, true
}

func hasSelection(v *editorWin) bool {
	_, _, ok := selectionBounds(v)
	return ok
}

func clearSelection(v *editorWin) {
	if v != nil {
		v.selActive = false
		v.markMode = false
	}
}

func toggleMark(v *editorWin) {
	if v == nil {
		return
	}
	if v.markMode {
		clearSelection(v)
		say("Mark Unset")
		return
	}
	v.markMode = true
	v.selActive = true
	v.selR = v.row
	v.selC = v.col
	say("Mark Set")
}

func setSelectionAnchor(v *editorWin) {
	if v != nil && !v.selActive {
		v.selActive = true
		v.selR = v.row
		v.selC = v.col
	}
}

func normalizeSelection(v *editorWin) {
	if v != nil && v.selActive && v.row == v.selR && v.col == v.selC {
		v.selActive = false
	}
}

func isSelectedCell(s, e textPos, row, col int) bool {
	if row < s.row || row > e.row {
		return false
	}
	if row == s.row && col < s.col {
		return false
	}
	if row == e.row && col >= e.col {
		return false
	}
	return true
}

func selectedText(v *editorWin) string {
	s, e, ok := selectionBounds(v)
	if !ok {
		return ""
	}
	if s.row == e.row {
		return runeSlice(v.lines[s.row], s.col, e.col)
	}
	parts := make([]string, 0, e.row-s.row+1)
	parts = append(parts, runeSlice(v.lines[s.row], s.col))
	for r := s.row + 1; r < e.row; r++ {
		parts = append(parts, v.lines[r])
	}
	parts = append(parts, runeSlice(v.lines[e.row], 0, e.col))
	return strings.Join(parts, "\n")
}

func deleteSelectionNoUndo(v *editorWin) bool {
	s, e, ok := selectionBounds(v)
	if !ok {
		v.selActive = false
		return false
	}
	prefix := runeSlice(v.lines[s.row], 0, s.col)
	suffix := runeSlice(v.lines[e.row], e.col)
	nl := make([]string, 0, len(v.lines)-(e.row-s.row))
	nl = append(nl, v.lines[:s.row]...)
	nl = append(nl, prefix+suffix)
	nl = append(nl, v.lines[e.row+1:]...)
	v.lines = nl
	v.row = s.row
	v.col = s.col
	v.selActive = false
	v.markMode = false
	v.dirty = true
	invalidateHL(v, s.row)
	ensureVisible(v)
	return true
}

func insertStringAtCursorNoUndo(v *editorWin, txt string) {
	txt = strings.ReplaceAll(txt, "\r\n", "\n")
	txt = strings.ReplaceAll(txt, "\r", "\n")
	parts := strings.Split(txt, "\n")
	startRow := v.row
	s := v.lines[v.row]
	prefix := runeSlice(s, 0, v.col)
	suffix := runeSlice(s, v.col)
	if len(parts) == 1 {
		v.lines[v.row] = prefix + parts[0] + suffix
		v.col += runeLen(parts[0])
	} else {
		nl := make([]string, 0, len(v.lines)+len(parts)-1)
		nl = append(nl, v.lines[:v.row]...)
		nl = append(nl, prefix+parts[0])
		for i := 1; i < len(parts)-1; i++ {
			nl = append(nl, parts[i])
		}
		nl = append(nl, parts[len(parts)-1]+suffix)
		nl = append(nl, v.lines[v.row+1:]...)
		v.lines = nl
		v.row += len(parts) - 1
		v.col = runeLen(parts[len(parts)-1])
	}
	v.selActive = false
	v.markMode = false
	v.dirty = true
	invalidateHL(v, startRow)
	ensureVisible(v)
}

func insertTextAtCursor(v *editorWin, txt string) {
	pushUndo(v)
	deleteSelectionNoUndo(v)
	insertStringAtCursorNoUndo(v, txt)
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
	deleteSelectionNoUndo(v)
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
	if hasSelection(v) {
		pushUndo(v)
		deleteSelectionNoUndo(v)
		return
	}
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
	if hasSelection(v) {
		pushUndo(v)
		deleteSelectionNoUndo(v)
		return
	}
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
	R = ""
	matchCase = false
}

func cutSelection(v *editorWin) {
	if !hasSelection(v) {
		say("Nothing selected")
		return
	}
	CB = selectedText(v)
	cbHasData = true
	pushUndo(v)
	deleteSelectionNoUndo(v)
}

func copySelection(v *editorWin) {
	if !hasSelection(v) {
		say("Nothing selected")
		return
	}
	CB = selectedText(v)
	cbHasData = true
	v.markMode = false
	say("Copied selection")
}

func pasteClipboard(v *editorWin) {
	if !cbHasData {
		say("Clipboard is empty")
		return
	}
	pushUndo(v)
	deleteSelectionNoUndo(v)
	insertStringAtCursorNoUndo(v, CB)
}

func selectAll(v *editorWin) {
	if v == nil || len(v.lines) == 0 {
		return
	}
	lastR := len(v.lines) - 1
	lastC := runeLen(v.lines[lastR])
	if lastR == 0 && lastC == 0 {
		clearSelection(v)
		v.row, v.col = 0, 0
		return
	}
	v.selActive = true
	v.markMode = false
	v.selR, v.selC = 0, 0
	v.row = lastR
	v.col = lastC
	ensureVisible(v)
}

func insertTimeDate(v *editorWin) {
	if v == nil {
		return
	}
	insertTextAtCursor(v, time.Now().Format("3:04 PM 1/2/2006"))
}

func runeKind(r rune) int {
	if unicode.IsSpace(r) {
		return 0
	}
	if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
		return 1
	}
	return 2
}

func moveWordLeft(v *editorWin) {
	if v.col == 0 {
		if v.row > 0 {
			v.row--
			v.col = runeLen(v.lines[v.row])
		}
		ensureVisible(v)
		return
	}
	rs := []rune(v.lines[v.row])
	c := min(v.col, len(rs))
	for c > 0 && runeKind(rs[c-1]) == 0 {
		c--
	}
	if c > 0 {
		k := runeKind(rs[c-1])
		for c > 0 && runeKind(rs[c-1]) == k {
			c--
		}
	}
	v.col = c
	ensureVisible(v)
}

func moveWordRight(v *editorWin) {
	rs := []rune(v.lines[v.row])
	if v.col >= len(rs) {
		if v.row < len(v.lines)-1 {
			v.row++
			v.col = 0
		}
		ensureVisible(v)
		return
	}
	c := v.col
	k := runeKind(rs[c])
	if k != 0 {
		for c < len(rs) && runeKind(rs[c]) == k {
			c++
		}
	}
	for c < len(rs) && runeKind(rs[c]) == 0 {
		c++
	}
	v.col = c
	ensureVisible(v)
}

func runeMatchAt(hay []rune, idx int, needle []rune, exact bool) bool {
	if idx < 0 || idx+len(needle) > len(hay) {
		return false
	}
	for i, nr := range needle {
		hr := hay[idx+i]
		if exact {
			if hr != nr {
				return false
			}
		} else if unicode.ToLower(hr) != unicode.ToLower(nr) {
			return false
		}
	}
	return true
}

func runeEqCase(a, b string, exact bool) bool {
	ra, rb := []rune(a), []rune(b)
	if len(ra) != len(rb) {
		return false
	}
	return runeMatchAt(ra, 0, rb, exact)
}

func findNextInWin(v *editorWin, query string, exact bool) bool {
	if v == nil || query == "" || len(v.lines) == 0 {
		return false
	}
	needle := []rune(query)
	startRow, startCol := v.row, v.col
	if s, e, ok := selectionBounds(v); ok {
		if v.row == e.row && v.col == e.col {
			startRow, startCol = e.row, e.col
		} else {
			startRow, startCol = s.row, s.col+1
		}
	}
	n := len(v.lines)
	for j := 0; j <= n; j++ {
		m := (startRow + j) % n
		rs := []rune(v.lines[m])
		from, to := 0, len(rs)
		if j == 0 {
			from = min(startCol, len(rs))
		} else if j == n {
			to = min(startCol+len(needle)-1, len(rs))
		}
		for c := from; c+len(needle) <= to; c++ {
			if j == n && c >= startCol {
				break
			}
			if runeMatchAt(rs, c, needle, exact) {
				v.selActive = true
				v.markMode = false
				v.selR, v.selC = m, c
				v.row, v.col = m, c+len(needle)
				ensureVisible(v)
				return true
			}
		}
	}
	return false
}

func findPrevInWin(v *editorWin, query string, exact bool) bool {
	if v == nil || query == "" || len(v.lines) == 0 {
		return false
	}
	needle := []rune(query)
	startRow, startCol := v.row, v.col
	if s, _, ok := selectionBounds(v); ok {
		startRow, startCol = s.row, s.col
	}
	n := len(v.lines)
	for j := 0; j <= n; j++ {
		m := (startRow - (j % n) + n) % n
		rs := []rune(v.lines[m])
		maxC := len(rs) - len(needle)
		minC := 0
		if j == 0 {
			maxC = min(maxC, startCol-1)
		} else if j == n {
			minC = max(0, startCol)
		}
		for c := maxC; c >= minC; c-- {
			if runeMatchAt(rs, c, needle, exact) {
				v.selActive = true
				v.markMode = false
				v.selR, v.selC = m, c
				v.row, v.col = m, c+len(needle)
				ensureVisible(v)
				return true
			}
		}
	}
	return false
}

func searchInWin(v *editorWin, query string) bool {
	return findNextInWin(v, query, matchCase)
}

func replaceCurrentInWin(v *editorWin, query, repl string, exact bool) bool {
	if v == nil || query == "" {
		return false
	}
	if hasSelection(v) && runeEqCase(selectedText(v), query, exact) {
		pushUndo(v)
		deleteSelectionNoUndo(v)
		insertStringAtCursorNoUndo(v, repl)
		findNextInWin(v, query, exact)
		return true
	}
	return findNextInWin(v, query, exact)
}

func replaceAllInWin(v *editorWin, query, repl string, exact bool) int {
	if v == nil || query == "" || len(v.lines) == 0 {
		return 0
	}
	needle := []rune(query)
	replRunes := []rune(repl)
	count := 0
	lastRow, lastCol := v.row, v.col
	newLines := make([]string, len(v.lines))
	for i, line := range v.lines {
		rs := []rune(line)
		var out []rune
		for c := 0; c < len(rs); {
			if runeMatchAt(rs, c, needle, exact) {
				out = append(out, replRunes...)
				c += len(needle)
				count++
				lastRow = i
				lastCol = len(out)
			} else {
				out = append(out, rs[c])
				c++
			}
		}
		newLines[i] = string(out)
	}
	if count == 0 {
		return 0
	}
	pushUndo(v)
	v.lines = newLines
	v.selActive = false
	v.markMode = false
	v.row = lastRow
	v.col = lastCol
	v.dirty = true
	invalidateHL(v, 0)
	ensureVisible(v)
	return count
}

func gotoLine(v *editorWin, line1 int) {
	if line1 < 1 {
		line1 = 1
	}
	if line1 > len(v.lines) {
		line1 = len(v.lines)
	}
	v.selActive = false
	v.markMode = false
	v.row = line1 - 1
	v.col = 0
	ensureVisible(v)
}
