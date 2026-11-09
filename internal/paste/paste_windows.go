//go:build windows

// Package paste puts what was copied back into the application the user was
// in before the panel opened, so a clipboard panel behaves like a paste.
package paste

import (
	"os"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")

	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadID   = user32.NewProc("GetWindowThreadProcessId")
	procIsWindow            = user32.NewProc("IsWindow")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procKeybdEvent          = user32.NewProc("keybd_event")
)

const (
	vkControl = 0x11
	vkV       = 0x56
	keyUp     = 0x0002
)

// Foreground is the window the user was in, or 0 when it belongs to this app
// (the panel or the settings page).
func Foreground() uintptr {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 || ours(hwnd) || !Alive(hwnd) {
		return 0
	}
	return hwnd
}

// Alive reports whether the window still exists.
func Alive(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	ok, _, _ := procIsWindow.Call(hwnd)
	return ok != 0
}

// PasteInto focuses target and presses Ctrl+V there. It reports false, having
// typed nothing, when the window cannot take the focus: the text then stays on
// the clipboard, where the user can paste it by hand.
func PasteInto(target uintptr) bool {
	if !Alive(target) {
		return false
	}
	// Hiding the panel usually hands the focus back by itself; give it a
	// moment, then ask for the window explicitly.
	deadline := time.Now().Add(500 * time.Millisecond)
	for {
		fg, _, _ := procGetForegroundWindow.Call()
		if fg == target {
			break
		}
		if time.Now().After(deadline) {
			return false
		}
		procSetForegroundWindow.Call(target)
		time.Sleep(40 * time.Millisecond)
	}
	// Let the target finish taking the focus before the keys arrive.
	time.Sleep(30 * time.Millisecond)
	procKeybdEvent.Call(vkControl, 0, 0, 0)
	procKeybdEvent.Call(vkV, 0, 0, 0)
	procKeybdEvent.Call(vkV, 0, keyUp, 0)
	procKeybdEvent.Call(vkControl, 0, keyUp, 0)
	return true
}

func ours(hwnd uintptr) bool {
	var pid uint32
	procGetWindowThreadID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid == uint32(os.Getpid())
}
