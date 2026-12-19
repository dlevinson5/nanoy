//go:build darwin && (amd64 || arm64)

package main

import (
	"os"
	"syscall"
	_ "unsafe"
)

const (
	cgEventSourceStateCombinedSessionState = 0
	cgEventSourceStateHIDSystemState       = 1
	cgEventFlagMaskShift                   = 0x00020000
	cgEventFlagMaskControl                 = 0x00040000
)

//go:linkname darwinSyscall syscall.syscall
func darwinSyscall(_, _, _, _ uintptr) (uintptr, uintptr, syscall.Errno)

var cgEventSourceFlagsStateTrampolineAddr uintptr

//go:cgo_import_dynamic libc_CGEventSourceFlagsState CGEventSourceFlagsState "/System/Library/Frameworks/CoreGraphics.framework/Versions/A/CoreGraphics"

// hostKeyModifiers queries macOS CoreGraphics modifier state so terminals like
// Apple Terminal.app—which strip the Shift modifier from Up/Down/Home/End/PgUp/PgDn
// escape sequences—still report held Shift and Control modifiers accurately.
func hostKeyModifiers() (shift, ctrl bool) {
	if os.Getenv("SSH_TTY") != "" || os.Getenv("SSH_CONNECTION") != "" {
		return false, false
	}
	f0, _, _ := darwinSyscall(cgEventSourceFlagsStateTrampolineAddr, cgEventSourceStateCombinedSessionState, 0, 0)
	f1, _, _ := darwinSyscall(cgEventSourceFlagsStateTrampolineAddr, cgEventSourceStateHIDSystemState, 0, 0)
	flags := f0 | f1
	return flags&cgEventFlagMaskShift != 0, flags&cgEventFlagMaskControl != 0
}
