//go:build !windows

package paste

// Foreground is 0 where the app cannot ask the desktop for the window in
// front, so a copy never tries to paste by itself.
func Foreground() uintptr { return 0 }

// Alive is false where windows are not tracked.
func Alive(uintptr) bool { return false }

// PasteInto does nothing here.
func PasteInto(uintptr) bool { return false }
