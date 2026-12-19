//go:build !darwin || (!amd64 && !arm64)

package main

func hostKeyModifiers() (shift, ctrl bool) {
	return false, false
}
