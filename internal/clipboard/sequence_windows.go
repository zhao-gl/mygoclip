//go:build windows

// Package clipboard exposes what the system tells about the clipboard without
// reading its contents.
package clipboard

import "syscall"

var (
	user32                = syscall.NewLazyDLL("user32.dll")
	procGetSequenceNumber = user32.NewProc("GetClipboardSequenceNumber")
)

// Sequence changes whenever the clipboard's owner or contents change. Reading
// it is free, so the watcher only touches text and images when it moves.
func Sequence() uint32 {
	n, _, _ := procGetSequenceNumber.Call()
	return uint32(n)
}
